// Learned from the owner's earlier perk module, web/src/i18n/countries.ts:1-40; changed: Vietnamese names only, no
// catalog words, no hooks.

import countries from "i18n-iso-countries"
import vietnameseCountries from "i18n-iso-countries/langs/vi.json"

/** The region first: the countries most profiles name, in the order they are offered. */
const regionFirst = [
  "VN",
  "SG",
  "TH",
  "MY",
  "ID",
  "PH",
  "JP",
  "KR",
  "CN",
  "HK",
  "TW",
  "IN",
  "AU",
  "AE",
  "US",
  "CA",
  "GB",
  "DE",
  "FR",
  "NL",
]

countries.registerLocale(vietnameseCountries)

/** The name of a country by its ISO 3166-1 alpha-2 code, or the code as it came. */
export function countryName(code: string): string {
  return countries.getName(code, "vi") ?? code
}

/** The countries a question offers, by code: the region first, then the rest. */
export const countryOptions: { value: string; label: string }[] = [
  ...regionFirst,
  ...Object.keys(countries.getAlpha2Codes())
    .filter((code) => !regionFirst.includes(code))
    .sort(),
].map((code) => ({ value: code, label: countryName(code) }))
