// Checks that the colours of src/index.css are readable: each text colour on the surfaces it is used on reaches 4.5:1
// (WCAG 2.2 AA for body text), and the focus ring 3:1 (WCAG 1.4.11), in the light and the dark theme.
// Modelled on kl3inIT/second-bite web/scripts/generate-tokens.mjs:48-118 @bc645da (the owner's own repository): the
// same luminance and contrast formulas, the `x-foreground` on `x` rule and the named pairs.
// It resolves var(), hex (with alpha), oklch() and color-mix(in srgb, ...) as the browser does, reading Tailwind's
// palette from tailwindcss/theme.css. Run: node scripts/check-tokens.mjs
import { readFile } from "node:fs/promises"
import { createRequire } from "node:module"

const MIN_TEXT_CONTRAST = 4.5
const MIN_UI_CONTRAST = 3

const require = createRequire(import.meta.url)
const theme = await readFile(require.resolve("tailwindcss/theme.css"), "utf8")
const css = await readFile(new URL("../src/index.css", import.meta.url), "utf8")

function declarations(text) {
  const out = {}
  for (const [, name, value] of text.matchAll(/(--[\w-]+)\s*:\s*([^;{}]+);/g)) out[name] = value.trim()
  return out
}
function rootBlocks(text) {
  return [...text.matchAll(/:root\s*\{([^}]*)\}/g)].map((m) => m[1]).join("\n")
}

const darkAt = css.indexOf("@media (prefers-color-scheme: dark) {")
if (darkAt < 0) throw new Error("src/index.css has no dark theme")
const palette = { ...declarations(theme), ...declarations([...css.matchAll(/@theme\s*\{([^}]*)\}/g)].join("\n")) }
const light = { ...palette, ...declarations(rootBlocks(css.slice(0, darkAt))) }
const dark = { ...light, ...declarations(rootBlocks(css.slice(darkAt))) }

// A colour is [r, g, b, a] with gamma-encoded sRGB channels in 0..1.
function hex(value) {
  let h = value.slice(1)
  if (h.length <= 4) h = [...h].map((c) => c + c).join("")
  const channel = (i) => Number.parseInt(h.slice(i, i + 2), 16) / 255
  return [channel(0), channel(2), channel(4), h.length === 8 ? channel(6) : 1]
}
function oklch(value) {
  const [l, c, h, a] = value
    .slice(6, -1)
    .replace("/", " ")
    .trim()
    .split(/\s+/)
    .map((part) => (part.endsWith("%") ? Number.parseFloat(part) / 100 : Number.parseFloat(part)))
  const rad = ((h || 0) * Math.PI) / 180
  const [L, A, B] = [l, c * Math.cos(rad), c * Math.sin(rad)]
  const lms = [
    L + 0.3963377774 * A + 0.2158037573 * B,
    L - 0.1055613458 * A - 0.0638541728 * B,
    L - 0.0894841775 * A - 1.291485548 * B,
  ].map((v) => v ** 3)
  const linear = [
    4.0767416621 * lms[0] - 3.3077115913 * lms[1] + 0.2309699292 * lms[2],
    -1.2684380046 * lms[0] + 2.6097574011 * lms[1] - 0.3413193965 * lms[2],
    -0.0041960863 * lms[0] - 0.7034186147 * lms[1] + 1.707614701 * lms[2],
  ]
  const encode = (v) => {
    const x = Math.min(1, Math.max(0, v))
    return x <= 0.0031308 ? 12.92 * x : 1.055 * x ** (1 / 2.4) - 0.055
  }
  return [...linear.map(encode), Number.isNaN(a) || a === undefined ? 1 : a]
}
// Splits "a, b" at the top-level comma.
function args(text) {
  const parts = []
  let depth = 0
  let start = 0
  for (let i = 0; i < text.length; i++) {
    if (text[i] === "(") depth++
    else if (text[i] === ")") depth--
    else if (text[i] === "," && depth === 0) {
      parts.push(text.slice(start, i).trim())
      start = i + 1
    }
  }
  return [...parts, text.slice(start).trim()]
}
function resolve(value, vars, seen = new Set()) {
  const v = value.trim()
  if (v.startsWith("var(")) {
    const name = args(v.slice(4, -1))[0]
    if (seen.has(name) || !(name in vars)) throw new Error(`cannot resolve ${name}`)
    return resolve(vars[name], vars, new Set([...seen, name]))
  }
  if (v === "transparent") return [0, 0, 0, 0]
  if (v.startsWith("#")) return hex(v)
  if (v.startsWith("oklch(")) return oklch(v)
  if (v.startsWith("color-mix(")) {
    const [space, first, second] = args(v.slice(10, -1))
    if (space !== "in srgb") throw new Error(`only color-mix(in srgb, ...) is checked: ${v}`)
    const [colour, percent] = first.split(/\s+(?=[\d.]+%$)/)
    const p = Number.parseFloat(percent) / 100
    const a = resolve(colour, vars, seen)
    const b = resolve(second, vars, seen)
    const alpha = a[3] * p + b[3] * (1 - p)
    if (alpha === 0) return [0, 0, 0, 0]
    // Premultiplied, as CSS Color 5 mixes.
    const rgb = [0, 1, 2].map((i) => (a[i] * a[3] * p + b[i] * b[3] * (1 - p)) / alpha)
    return [...rgb, alpha]
  }
  throw new Error(`cannot read colour ${v}`)
}
function over(top, bottom) {
  const a = top[3]
  return [0, 1, 2].map((i) => top[i] * a + bottom[i] * (1 - a)).concat(1)
}

// Relative luminance and contrast ratio as WCAG 2.2 defines them (second-bite generate-tokens.mjs:48-59).
function luminance([r, g, b]) {
  const [R, G, B] = [r, g, b].map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * R + 0.7152 * G + 0.0722 * B
}
function contrast(a, b) {
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (high + 0.05) / (low + 0.05)
}

// [text, surface, minimum]. A surface with alpha lies on the page; text with alpha lies on its surface.
const pairs = [
  ["foreground", "background"],
  ["foreground", "card"],
  ["card-foreground", "card"],
  ["popover-foreground", "popover"],
  ["primary-foreground", "primary"],
  ["secondary-foreground", "secondary"],
  ["accent-foreground", "accent"],
  ["muted-foreground", "background"],
  ["muted-foreground", "card"],
  ["muted-foreground", "muted"],
  ["destructive", "card"],
  ["destructive", "background"],
  ["destructive-foreground", "destructive-muted"],
  ["success-foreground", "success-muted"],
  ["warning-foreground", "warning-muted"],
  ["sidebar-foreground", "sidebar"],
  ["sidebar-primary-foreground", "sidebar-primary"],
  ["sidebar-accent-foreground", "sidebar-accent"],
  // The brand mark's icon on both ends of --brand-grad.
  ["brand-foreground", "brand-light"],
  ["brand-foreground", "brand-dark"],
  ["avatar-foreground", "avatar-clay"],
  ["avatar-foreground", "avatar-rose"],
  ["avatar-foreground", "avatar-indigo"],
  ["avatar-foreground", "avatar-olive"],
  ["ring", "card", MIN_UI_CONTRAST],
  ["ring", "background", MIN_UI_CONTRAST],
]

// Why white cannot be the ink on the brand (owner, 2026-12-15): printed for the pull request.
const white = [1, 1, 1, 1]
const notes = ["brand", "brand-dark"].map(
  (name) =>
    `white on --${name} (${light[`--${name}`]}): ${contrast(white, resolve(light[`--${name}`], light)).toFixed(2)}:1`,
)

const failures = []
const lines = []
for (const [label, vars] of [
  ["light", light],
  ["dark", dark],
]) {
  const page = resolve(vars["--background"], vars)
  for (const [fore, back, minimum = MIN_TEXT_CONTRAST] of pairs) {
    const surface = over(resolve(vars[`--${back}`], vars), page)
    const text = over(resolve(vars[`--${fore}`], vars), surface)
    const ratio = contrast(text, surface)
    const line = `${label.padEnd(5)} ${`--${fore}`.padEnd(30)} on ${`--${back}`.padEnd(20)} ${ratio.toFixed(2)}:1 (needs ${minimum}:1)`
    lines.push(`${ratio < minimum ? "FAIL" : "ok  "} ${line}`)
    if (ratio < minimum) failures.push(line)
  }
}
console.log(lines.join("\n"))
console.log(notes.join("\n"))
if (failures.length > 0) {
  console.error(`\nThese colour pairs of src/index.css are too weak:\n  ${failures.join("\n  ")}`)
  process.exit(1)
}
