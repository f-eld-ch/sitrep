export type ImportMode = "VERBATIM" | "COPY";

export type ImportShiftKind = "NONE" | "TO_NOW" | "TO_TIME";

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
  /** Bundles are not signed yet, so their origin cannot be verified. */
  signed: boolean;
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
  warnings: string[];
  errorCode: string | null;
  errorMessage: string | null;
}
