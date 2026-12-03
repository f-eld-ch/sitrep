import { describe, expect, it } from "vitest";
import { toIncidentImport } from "./mapper";

const wire: Parameters<typeof toIncidentImport>[0] = {
  id: "imp-1",
  state: "READY",
  uploadedBytes: 1234,
  processedEvents: 0,
  totalEvents: 40,
  incidentId: null,
  finalized: false,
  warnings: [],
  errorCode: null,
  errorMessage: null,
  preview: {
    sourceInstance: "kanton",
    sitrepVersion: "26.12.0",
    sourceIncidentId: "inc-1",
    incidentName: "Hochwasser",
    exportedAt: "2026-12-01T10:00:00Z",
    firstEventAt: "2026-11-30T08:00:00Z",
    lastEventAt: "2026-11-30T20:00:00Z",
    events: 40,
    messages: 12,
    layers: 2,
    features: 9,
    resources: 3,
    schadenplaetze: 1,
    attachments: 2,
    attachmentBytes: 2048,
    includesAttachments: true,
    unsupported: [],
    exists: false,
    signed: false,
    signature: "NONE",
    signer: "",
    signerKeyId: "",
    signatureReason: "",
  },
};

describe("toIncidentImport", () => {
  it("maps the preview and turns the timestamps into dates", () => {
    const result = toIncidentImport(wire);

    expect(result.state).toBe("READY");
    expect(result.preview?.incidentName).toBe("Hochwasser");
    expect(result.preview?.exportedAt).toEqual(new Date("2026-12-01T10:00:00Z"));
    expect(result.preview?.lastEventAt).toEqual(new Date("2026-11-30T20:00:00Z"));
    expect(result.incidentId).toBeNull();
  });

  it("has no preview before the bundle is checked", () => {
    expect(toIncidentImport({ ...wire, state: "UPLOADED", preview: null }).preview).toBeNull();
  });

  it("falls back to FAILED for a state it does not know", () => {
    expect(toIncidentImport({ ...wire, state: "SOMETHING_NEW" as never }).state).toBe("FAILED");
  });

  it("keeps the error of a failed import", () => {
    const result = toIncidentImport({
      ...wire,
      state: "FAILED",
      errorCode: "IMPORT_INVALID",
      errorMessage: "bundle: invalid",
    });

    expect(result.errorCode).toBe("IMPORT_INVALID");
    expect(result.errorMessage).toBe("bundle: invalid");
  });
});
