/** go-fast-core's document model, as JSON: see https://github.com/go-fast-docs/go-fast-core. */
export type Document = Record<string, any>;

export type Format = 'json' | 'markdown' | 'text';

export interface Options {
  /** What to give: the JSON model (default), or Markdown or text as a string. */
  format?: Format;
  /** Opens an encrypted file; passed to the command in its environment, never on its command line. */
  password?: string;
  /** Milliseconds before the command is stopped (extract and extractBytes). */
  timeout?: number;
  /** Stops the command when aborted. */
  signal?: AbortSignal;
  /** Inline styling, links and declared display of ranges of text. */
  spans?: boolean;
  /** The cells of spreadsheets with their types and formulas. */
  cells?: boolean;
  /** Images: none, a block for each (default), or with their bytes. */
  images?: 'none' | 'meta' | 'data';
  /** In Markdown and text, embedded documents (default true); "separate": each as a document of its own. */
  children?: boolean | 'separate';
  furniture?: boolean;
  stored?: boolean | string | string[];
  partMarkers?: boolean;
  /** In Markdown and text, a line before each block with its place, so that a chunk keeps its citation. */
  locMarkers?: boolean;
  excludeDisplay?: boolean | string | string[];
  charset?: string;
  /** Files of private keys, for files encrypted for a certificate. */
  keys?: string | string[];
  /** go-fast-xml profile files. */
  xmlProfiles?: string | string[];
  xmlAttributes?: boolean;
  maxInputBytes?: number;
  maxDecodedBytes?: number;
  maxTextBytes?: number;
  maxDepth?: number;
  maxMemberBytes?: number;
  maxArchiveBytes?: number;
  maxMemoryBytes?: number;
}

export interface ManyOptions extends Omit<Options, 'timeout'> {
  /** Files read at once (default: the number of processors). */
  workers?: number;
}

export type Result =
  | { path: string; ok: true; document: Document | string }
  | { path: string; ok: false; error: ExtractError }
  | { path: string; ok: false; skipped: string };

/** Read one document: the JSON model, or Markdown or text as a string. */
export function extract(file: string, opts?: Options & { format?: 'json' }): Promise<Document>;
export function extract(file: string, opts: Options & { format: 'markdown' | 'text' }): Promise<string>;
/** Read one document from its bytes; its format is told from them. */
export function extractBytes(data: Uint8Array | ArrayBuffer, opts?: Options & { format?: 'json' }): Promise<Document>;
export function extractBytes(data: Uint8Array | ArrayBuffer, opts: Options & { format: 'markdown' | 'text' }): Promise<string>;
/** Read many files, directories and archives with one command, in order, as they are read. */
export function extractMany(paths: Iterable<string>, opts?: ManyOptions): AsyncGenerator<Result, void, undefined>;
/** The version of the gofast command, as "v0.7.3". */
export function version(): string;
/** The path of the gofast command this package runs. */
export function binaryPath(): string;

export class ExtractError extends Error {
  /** Why: not_found, malformed, unsupported, password_required, wrong_password, key_required, limit_exceeded, skipped or failed. */
  kind: string;
  /** The path given, "-" for bytes, null when the command itself failed. */
  path: string | null;
  /** The command's message. */
  detail: string;
  stderr: string;
}
export class NotFoundError extends ExtractError {}
export class MalformedError extends ExtractError {}
export class UnsupportedError extends ExtractError {}
export class PasswordRequiredError extends ExtractError {}
export class WrongPasswordError extends ExtractError {}
export class KeyRequiredError extends ExtractError {}
export class LimitExceededError extends ExtractError {}
