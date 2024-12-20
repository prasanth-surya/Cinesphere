import { useNotificationActions, useNotifySettings } from '../notifications'

// Which notices to get. Each one can be switched off on its own.
export function NotificationsCard() {
  const settings = useNotifySettings()
  const { save } = useNotificationActions()
  if (!settings.data) return null
  const s = settings.data
  return (
    <section className="card account-card" id="notifications">
      <h2>Notifications</h2>
      <label className="check">
        <input type="checkbox" checked={s.social} onChange={(e) => save.mutate({ ...s, social: e.target.checked })} /> New followers and likes on my reviews
      </label>
      <label className="check">
        <input type="checkbox" checked={s.releases} onChange={(e) => save.mutate({ ...s, releases: e.target.checked })} /> When something on my watchlist comes out
      </label>
      {save.isError && <p className="error">Could not save.</p>}
    </section>
  )
}
