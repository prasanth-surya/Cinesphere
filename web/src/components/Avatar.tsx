import type { Person } from '../social'

// A round picture, or the first letter of the name when there is none.
export function Avatar({ person, size = 40 }: { person: Person; size?: number }) {
  return (
    <div className="avatar" style={{ width: size, height: size, fontSize: size / 2.4 }} aria-hidden="true">
      {person.picture ? <img src={person.picture} alt="" referrerPolicy="no-referrer" /> : (person.name || person.username).slice(0, 1).toUpperCase()}
    </div>
  )
}
