// Only accept the small, fixed-length POSTs made by the desktop app.
// Neither request headers nor raw installation IDs are written to D1.
const empty = status => new Response(null, { status })

export default {
  async fetch(request, env) {
    if (new URL(request.url).pathname !== '/v1/activity') return empty(404)
    if (request.method !== 'POST') return empty(405)
    if (request.headers.get('Content-Type') !== 'application/json') return empty(415)
    const length = Number(request.headers.get('Content-Length'))
    if (!Number.isInteger(length) || length < 1 || length > 256) return empty(413)
    const { success } = await env.LIMIT.limit({ key: request.headers.get('CF-Connecting-IP') || 'local' })
    if (!success) return empty(429)

    const data = await request.json().catch(() => null)
    if (!data || Object.keys(data).length !== 3) return empty(400)
    const { installation, version, day } = data
    if (typeof installation !== 'string' || !/^[a-f0-9]{32}$/.test(installation) ||
        typeof version !== 'string' || !/^\d{1,5}\.\d{1,5}\.\d{1,5}$/.test(version) ||
        day !== new Date().toISOString().slice(0, 10)) return empty(400)

    const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(installation))
    const id = Array.from(new Uint8Array(digest), b => b.toString(16).padStart(2, '0')).join('')
    await env.CLEANUP.getByName('activity').ensureScheduled()
    await env.DB.prepare(
      `INSERT INTO activity (installation, day, version, first_seen)
       VALUES (?1, ?2, ?3, NOT EXISTS (
         SELECT 1 FROM activity WHERE installation = ?1 AND day >= date(?2, '-89 days')
       )) ON CONFLICT DO NOTHING`
    ).bind(id, day, version).run()
    return empty(204)
  }
}
