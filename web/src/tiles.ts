import type { Language } from './catalog'
import { label } from './profile'
import type { Tile } from './components/Tiles'

// A letter from each language's own script, with the language's own name.
// TMDB leaves the native name empty for many languages, so the common ones
// are spelled out here. Latin-script languages get a letter that marks them out.
const script: Record<string, [string, string]> = {
  hi: ['अ', 'हिन्दी'], te: ['అ', 'తెలుగు'], ta: ['அ', 'தமிழ்'], ml: ['അ', 'മലയാളം'], kn: ['ಅ', 'ಕನ್ನಡ'],
  bn: ['অ', 'বাংলা'], mr: ['म', 'मराठी'], pa: ['ਪ', 'ਪੰਜਾਬੀ'], gu: ['ગ', 'ગુજરાતી'], ur: ['ا', 'اردو'],
  ko: ['한', '한국어'], ja: ['あ', '日本語'], zh: ['中', '中文'], cn: ['粵', '廣東話'], th: ['ก', 'ไทย'],
  ru: ['Я', 'Русский'], uk: ['Ї', 'Українська'], el: ['Ω', 'Ελληνικά'], he: ['א', 'עברית'], ar: ['ع', 'العربية'], fa: ['ف', 'فارسی'],
  en: ['A', ''], es: ['Ñ', 'Español'], fr: ['É', 'Français'], de: ['ß', 'Deutsch'], it: ['È', 'Italiano'], pt: ['Ã', 'Português'],
  nl: ['IJ', 'Nederlands'], tr: ['Ç', 'Türkçe'], pl: ['Ł', 'Polski'], sv: ['Å', 'Svenska'], da: ['Ø', 'Dansk'], no: ['Æ', 'Norsk'],
  fi: ['Ä', 'Suomi'], cs: ['Ř', 'Čeština'], hu: ['Ő', 'Magyar'], ro: ['Ș', 'Română'], id: ['Ng', 'Bahasa Indonesia'], vi: ['Đ', 'Tiếng Việt'],
  tl: ['Ng', 'Filipino'], is: ['Þ', 'Íslenska'],
}

export function languageTiles(langs: Language[]): Tile[] {
  return langs.map((l) => {
    const known = script[l.iso_639_1]
    const native = known?.[1] || (l.name && l.name !== l.english_name ? l.name : '')
    const glyph = known?.[0] ?? (native ? Array.from(native)[0].toUpperCase() : l.english_name[0])
    return { key: l.iso_639_1, label: l.english_name, sub: native || undefined, glyph }
  })
}

export const styleBlurb: Record<string, string> = {
  'mind-bending': 'Films that mess with your head',
  twists: 'Endings you never saw coming',
  'slow-burn': 'Takes its time, then lands',
  emotional: 'Bring tissues',
  'complex-characters': 'People who are more than one thing',
  realistic: 'Could happen next door',
  dark: 'Comfortable with the uncomfortable',
  nonlinear: 'Told out of order, on purpose',
  'world-building': 'Places you can get lost in',
  visual: 'Every frame a painting',
  'character-driven': 'Less plot, more people',
  'fast-paced': 'No time to breathe',
}

export const optionBlurb: Record<string, Record<string, string>> = {
  kinds: { movie: 'One sitting, done', tv: 'Something to come back to' },
  time: { '30m': 'An episode or two', '1h': 'A short film or a few episodes', '2h': 'A full movie', binge: 'Lose the evening' },
  runtime: { short: 'Done before bedtime', medium: 'The usual', long: 'Epics welcome' },
  era: { classic: 'Older than 2000', modern: 'This century', any: 'Good is good' },
  reach: { popular: 'What everyone is watching', hidden: 'Well rated, rarely seen', mix: 'A bit of both' },
  audio: { original: 'As it was made', dubbed: 'In my language', either: 'Whichever is there' },
  show_status: { completed: 'Binge to the end', running: 'Follow week by week', either: 'Either way' },
}

export function optionTiles(group: string, options: string[]): Tile[] {
  return options.map((o) => ({ key: o, label: label(group, o), sub: optionBlurb[group]?.[o] }))
}
