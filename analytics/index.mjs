import { DurableObject } from 'cloudflare:workers'
import { scheduleCleanup, runCleanup } from './cleanup.mjs'

export { default } from './worker.mjs'

// A single alarm per database. No installation data is sent to this object.
export class Cleanup extends DurableObject {
  async ensureScheduled() {
    await scheduleCleanup(this.ctx.storage)
  }

  async alarm() {
    await runCleanup(this.ctx.storage, this.env.DB)
  }
}
