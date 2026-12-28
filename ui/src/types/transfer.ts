export type ImportMode = "VERBATIM" | "COPY";

export type ImportShiftKind = "NONE" | "TO_NOW" | "TO_TIME";

/** What is known about who signed a bundle. */
export type ImportSignature = "NONE" | "VERIFIED" | "UNVERIFIABLE" | "INVALID";

export type ImportState =
  | "UPLOADING"
  | "UPLOADED"
  | "READY"
  | "IMPORTING"
  | "PROJECTING"
  | "DONE"
  | "FAILED"
  | "INTERRUPTED";

/** What reading an uploaded incident bundle found out. */
export interface ImportPreview {
  sourceInstance: string;
  sitrepVersion: string;
  sourceIncidentId: string;
  incidentName: string;
  exportedAt: Date;
  firstEventAt: Date;
  lastEventAt: Date;
  events: number;
  messages: number;
  layers: number;
  features: number;
  resources: number;
  schadenplaetze: number;
  attachments: number;
  attachmentBytes: number;
  includesAttachments: boolean;
  /** Event types this server does not know; the import is refused while there are any. */
  unsupported: string[];
  /** The incident already exists on this server. */
  exists: boolean;
  /** The bundle carries a signature, whether or not it could be verified. */
  signed: boolean;
  signature: ImportSignature;
  /** The server that signed, as the bundle names it; trustworthy only when `signature` is VERIFIED. */
  signer: string;
  /** The ID (fingerprint) of the key that signed. */
  signerKeyId: string;
  /** Why a signature could not be verified. */
  signatureReason: string;
}

/** An incident import: an upload, then a preview, then a background job. */
export interface IncidentImport {
  id: string;
  state: ImportState;
  uploadedBytes: number;
  preview: ImportPreview | null;
  processedEvents: number;
  totalEvents: number;
  /** Set once the import is done. */
  incidentId: string | null;
  finalized: boolean;
  warnings: string[];
  errorCode: string | null;
  errorMessage: string | null;
}
