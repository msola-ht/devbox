export { cn } from "cn";

export function formatPathForDisplay(path: string): string {
  return /\s{2}|\s$/.test(path) ? `“${path}”` : path;
}

export function getErrorMessage(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback;
}
