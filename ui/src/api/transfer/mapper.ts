import type { IncidentImport, ImportPreview, ImportSignature, ImportState } from "types";
import type { IncidentImportStatusQuery } from "gql/next";
import { toDate, toEnum } from "../common/mapper";

const IMPORT_SIGNATURES: readonly ImportSignature[] = [
  "NONE",
  "VERIFIED",
  "UNVERIFIABLE",
  "INVALID",
];

const IMPORT_STATES: readonly ImportState[] = [
  "UPLOADING",
  "UPLOADED",
  "READY",
  "IMPORTING",
  "PROJECTING",
  "DONE",
  "FAILED",
  "INTERRUPTED",
];

type WireImport = IncidentImportStatusQuery["incidentImportStatus"];

export function toImportPreview(w: NonNullable<WireImport["preview"]>): ImportPreview {
  return {
    sourceInstance: w.sourceInstance,
    sitrepVersion: w.sitrepVersion,
    sourceIncidentId: w.sourceIncidentId,
    incidentName: w.incidentName,
    exportedAt: toDate(w.exportedAt),
    firstEventAt: toDate(w.firstEventAt),
    lastEventAt: toDate(w.lastEventAt),
    events: w.events,
    messages: w.messages,
    layers: w.layers,
    features: w.features,
    resources: w.resources,
    schadenplaetze: w.schadenplaetze,
    attachments: w.attachments,
    attachmentBytes: w.attachmentBytes,
    includesAttachments: w.includesAttachments,
    unsupported: w.unsupported,
    exists: w.exists,
    signed: w.signed,
    signature: toEnum(IMPORT_SIGNATURES, w.signature, "NONE"),
    signer: w.signer,
    signerKeyId: w.signerKeyId,
    signatureReason: w.signatureReason,
  };
}

export function toIncidentImport(w: WireImport): IncidentImport {
  return {
    id: w.id,
    state: toEnum(IMPORT_STATES, w.state, "FAILED"),
    uploadedBytes: w.uploadedBytes,
    preview: w.preview ? toImportPreview(w.preview) : null,
    processedEvents: w.processedEvents,
    totalEvents: w.totalEvents,
    incidentId: w.incidentId ?? null,
    finalized: w.finalized,
    warnings: w.warnings,
    errorCode: w.errorCode ?? null,
    errorMessage: w.errorMessage ?? null,
  };
}
