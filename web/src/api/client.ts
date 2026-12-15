import { client } from "./generated/client.gen"

// The page holds no token: the browser sends the HttpOnly session cookie to its own origin, and the server's
// cross-origin check refuses a changing call another site sends.
// The product speaks Vietnamese only, so the server's problems are asked for in Vietnamese whatever the browser's
// language.
client.setConfig({ credentials: "same-origin", headers: { "Accept-Language": "vi" } })

// A refused request answers an RFC 9457 problem with the server's own code and a Vietnamese detail.
export type Problem = { status?: number; code?: string; detail?: string }

export function problemOf(error: unknown): Problem {
  return typeof error === "object" && error !== null ? (error as Problem) : {}
}

export function messageOf(error: unknown): string {
  return problemOf(error).detail ?? "Có lỗi xảy ra. Thử lại sau giây lát."
}
