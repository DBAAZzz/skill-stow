export async function scheduleCleanup(storage) {
  if (await storage.getAlarm() !== null) return
  const next = new Date()
  next.setUTCHours(24, 5, 0, 0)
  await storage.setAlarm(next.getTime())
}

export async function runCleanup(storage, db) {
  try {
    await db.prepare("DELETE FROM activity WHERE day < date('now', '-89 days')").run()
  } catch {
    // A long D1 outage must not permanently stop expiry.
    await storage.setAlarm(Date.now() + 15 * 60_000)
    return
  }
  await scheduleCleanup(storage)
}
