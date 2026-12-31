import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { DatabaseSync } from 'node:sqlite'
import test from 'node:test'
import worker from './worker.mjs'
import { scheduleCleanup, runCleanup } from './cleanup.mjs'

const read = path => readFileSync(new URL(path, import.meta.url), 'utf8')
const queries = read('report.sql').split(';').map(q => q.trim()).filter(Boolean)

function fixture() {
  const db = new DatabaseSync(':memory:')
  db.exec(read('migrations/0001_activity.sql'))
  const storage = {
    next: null,
    getAlarm() { return this.next },
    setAlarm(at) { this.next = at }
  }
  const env = {
    CLEANUP: { getByName: () => ({ ensureScheduled: () => scheduleCleanup(storage) }) },
    DB: { prepare(sql) {
      const statement = db.prepare(sql)
      return {
        bind: (...params) => ({ run: () => statement.run(...params) }),
        run: () => statement.run()
      }
    } },
    LIMIT: { limit: async () => ({ success: true }) }
  }
  return { db, env, storage }
}

const activity = {
  installation: '0123456789abcdef0123456789abcdef',
  day: new Date().toISOString().slice(0, 10),
  version: '0.10.1'
}

function post(env, data, headers = {}) {
  const body = JSON.stringify(data)
  return worker.fetch(new Request('https://example.test/v1/activity', {
    method: 'POST', body,
    headers: { 'Content-Type': 'application/json', 'Content-Length': String(body.length), ...headers }
  }), env)
}

test('accept one row per install per day, without the original ID', async () => {
  const { db, env } = fixture()
  assert.equal((await post(env, activity)).status, 204)
  assert.equal((await post(env, activity)).status, 204)
  const rows = db.prepare('SELECT * FROM activity').all()
  assert.equal(rows.length, 1)
  assert.equal(rows[0].first_seen, 1)
  assert.match(rows[0].installation, /^[0-9a-f]{64}$/)
  assert.notEqual(rows[0].installation, activity.installation)
  db.exec("UPDATE activity SET day = date('now', '-1 day')")
  await post(env, activity)
  assert.equal(db.prepare('SELECT sum(first_seen) AS n FROM activity').get().n, 1)
  assert.equal(db.prepare(queries[0]).get().mau, 1)
})

test('reject unexpected fields, bad payloads, reads and excessive traffic', async () => {
  const { db, env } = fixture()
  for (const change of [{ extra: 'data' }, { day: '2001-01-01' }, { installation: 'bad' }, { version: 'not-a-version' }]) {
    assert.equal((await post(env, { ...activity, ...change })).status, 400)
  }
  assert.equal((await post(env, activity, { 'Content-Length': '300' })).status, 413)
  assert.equal((await post(env, activity, { 'Content-Type': 'text/plain' })).status, 415)
  assert.equal((await worker.fetch(new Request('https://example.test/v1/activity'), env)).status, 405)
  assert.equal((await worker.fetch(new Request('https://example.test/report'), env)).status, 404)
  env.LIMIT.limit = () => ({ success: false })
  assert.equal((await post(env, activity)).status, 429)
  assert.equal(db.prepare('SELECT count(*) n FROM activity').get().n, 0)
})

test('rolling windows, exact-day returns, immature cohorts and expiry', async () => {
  const { db, env, storage } = fixture()
  const report = () => queries.map(sql => db.prepare(sql).all())
  assert.ok(report()[3].every(row => row.retention_pct === null))
  const insert = db.prepare("INSERT INTO activity VALUES (?, date('now', ?), ?, ?)")
  for (const [id, days] of Object.entries({
    a: [31, 30, 24, 1, 0], b: [31, 29], c: [1], d: [90, 89, 6], e: [7], f: [30]
  })) {
    days.forEach((n, i) => insert.run(id, '-' + n + ' days', n ? '1.0.0' : '2.0.0', Number(i === 0)))
  }
  await runCleanup(storage, env.DB)
  assert.equal(new Date(storage.next).toISOString().slice(11), '00:05:00.000Z')
  assert.equal(db.prepare('SELECT count(*) AS n FROM activity').get().n, 12)
  const [[totals], daily, versions, retention] = report()
  assert.deepEqual([totals.dau, totals.wau, totals.mau], [1, 3, 5])
  assert.equal(daily[0].dau, 1)
  assert.deepEqual(versions.map(r => r.active_30d), [4, 1])
  assert.deepEqual(retention.map(r => [r.days_after_first_seen, r.eligible, r.returned, r.retention_pct]),
    [[1, 4, 1, 25], [7, 3, 1, 33.3], [30, 2, 1, 50]])
})

test('first activity arms cleanup, retries do not postpone it', async () => {
  const { env, storage } = fixture()
  await post(env, activity)
  assert.ok(storage.next > Date.now())
  const now = Date.now()
  await runCleanup(storage, { prepare() { throw new Error('D1 unavailable') } })
  const retry = storage.next
  assert.ok(retry >= now + 900_000 && retry <= Date.now() + 900_000)
  await post(env, activity)
  assert.equal(storage.next, retry)
})
