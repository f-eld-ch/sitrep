import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { readyResult } from "api/testing/results";
import type { IncidentImport } from "types";
import Import from "./Import";

const flag = vi.hoisted(() => ({ on: true }));
vi.mock("@openfeature/react-sdk", () => ({ useBooleanFlagValue: () => flag.on }));
vi.mock("react-i18next", () => ({
  useTranslation: () => ({
    t: (k: string, o?: Record<string, unknown>) => (o ? `${k}${JSON.stringify(o)}` : k),
  }),
}));
vi.mock("dayjs", () => ({ __esModule: true, default: () => ({ format: () => "formatted" }) }));
vi.mock("components", () => ({ Spinner: () => <div data-testid="spinner" /> }));
vi.mock("react-router", () => ({
  Navigate: ({ to }: { to: string }) => <p>navigate {to}</p>,
  Link: ({ to, children, ...rest }: { to: string; children: React.ReactNode }) => (
    <a href={to} {...rest}>
      {children}
    </a>
  ),
}));

const begin = vi.fn();
const upload = vi.fn();
const preview = vi.fn();
const confirm = vi.fn();
const discard = vi.fn();
const idle = { loading: false, error: undefined };
const status = vi.hoisted(() => ({ value: null as IncidentImport | null }));

vi.mock("api", () => ({
  isApiError: () => false,
  useBeginImport: () => [begin, idle],
  useUploadImport: () => [upload, { ...idle, uploaded: 0 }],
  usePreviewImport: () => [preview, idle],
  useConfirmImport: () => [confirm, idle],
  useDiscardImport: () => [discard, idle],
  useImportStatus: () => ({
    status: "ready",
    data: { import: status.value },
    error: undefined,
    isRefreshing: false,
    refresh: () => {},
  }),
  useIncidents: () =>
    readyResult({
      incidents: [
        { id: "p1", name: "Parent", parentId: null, canWrite: true, closedAt: null },
        { id: "c1", name: "Child", parentId: "p1", canWrite: true, closedAt: null },
      ],
    }),
}));

const base: IncidentImport = {
  id: "imp-1",
  state: "READY",
  uploadedBytes: 100,
  preview: {
    sourceInstance: "kanton",
    sitrepVersion: "26.12.0",
    sourceIncidentId: "inc-1",
    incidentName: "Hochwasser",
    exportedAt: new Date("2026-12-01"),
    firstEventAt: new Date("2026-11-30"),
    lastEventAt: new Date("2026-11-30"),
    events: 40,
    messages: 12,
    layers: 2,
    features: 9,
    resources: 3,
    schadenplaetze: 1,
    attachments: 0,
    attachmentBytes: 0,
    includesAttachments: false,
    unsupported: [],
    exists: false,
    signed: false,
    signature: "NONE" as const,
    signer: "",
    signerKeyId: "",
    signatureReason: "",
  },
  processedEvents: 0,
  totalEvents: 40,
  incidentId: null,
  finalized: false,
  warnings: [],
  errorCode: null,
  errorMessage: null,
};

async function uploadAndCheck(result: IncidentImport) {
  begin.mockResolvedValue({ ...base, state: "UPLOADING", preview: null });
  upload.mockResolvedValue(undefined);
  preview.mockResolvedValue(result);

  render(<Import />);
  const file = new File(["x"], "hochwasser.sitrep");
  await act(async () =>
    fireEvent.change(screen.getByTestId("import-file"), { target: { files: [file] } }),
  );
  await act(async () => fireEvent.click(screen.getByTestId("start-upload")));
}

beforeEach(() => {
  flag.on = true;
  status.value = null;
  [begin, upload, preview, confirm, discard].forEach((m) => m.mockReset());
});

describe("Import", () => {
  it("goes back to the list while the feature flag is off", () => {
    flag.on = false;
    render(<Import />);

    expect(screen.getByText("navigate ../list")).toBeInTheDocument();
  });

  it("needs a file before it uploads", () => {
    render(<Import />);

    expect(screen.getByTestId("start-upload")).toBeDisabled();
  });

  it("uploads the file, then shows what it contains and warns that it is unsigned", async () => {
    await uploadAndCheck(base);

    expect(begin).toHaveBeenCalled();
    expect(upload).toHaveBeenCalledWith(expect.objectContaining({ id: "imp-1" }));
    expect(preview).toHaveBeenCalledWith({ id: "imp-1" });
    expect(await screen.findByText("Hochwasser")).toBeInTheDocument();
    expect(screen.getByText("incidentTransfer.unsigned")).toBeInTheDocument();
  });

  it("imports as a copy by default and passes the chosen parent", async () => {
    confirm.mockResolvedValue({ ...base, state: "IMPORTING" });
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    const selects = screen.getAllByRole("combobox");
    fireEvent.change(selects[selects.length - 1], { target: { value: "p1" } });
    await act(async () => fireEvent.click(screen.getByTestId("confirm-import")));

    expect(confirm).toHaveBeenCalledWith({
      id: "imp-1",
      mode: "COPY",
      shiftKind: "NONE",
      shiftTo: undefined,
      wholeDays: false,
      parentId: "p1",
    });
  });

  it("offers only child-free open incidents as parent", async () => {
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    expect(screen.getByRole("option", { name: "Parent" })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: "Child" })).toBeNull();
  });

  it("forces a copy when the incident already exists here", async () => {
    await uploadAndCheck({ ...base, preview: { ...base.preview!, exists: true } });

    await screen.findByText("Hochwasser");
    const [copy, verbatim] = screen.getAllByRole("radio");
    expect(verbatim).toBeDisabled();
    expect(copy).toBeChecked();
    const notice = screen.getByTestId("notice-exists");
    expect(notice).toHaveTextContent("incidentTransfer.existsTitle");
    expect(notice).toHaveTextContent("incidentTransfer.exists");
    expect(notice.querySelector("svg")).not.toBeNull();
  });

  it("refuses to import a file that needs a newer server", async () => {
    await uploadAndCheck({ ...base, preview: { ...base.preview!, unsupported: ["Message/New"] } });

    await screen.findByText("Hochwasser");
    expect(screen.getByTestId("confirm-import")).toBeDisabled();
  });

  it("needs a time when the times are moved to a chosen one", async () => {
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    fireEvent.change(screen.getByLabelText("incidentTransfer.shift"), {
      target: { value: "TO_TIME" },
    });

    expect(screen.getByTestId("confirm-import")).toBeDisabled();
  });

  it("shows the progress of a running import", async () => {
    status.value = { ...base, state: "IMPORTING", processedEvents: 10 };
    await uploadAndCheck(status.value);

    await waitFor(() =>
      expect(screen.getByText(/incidentTransfer.importing/)).toHaveTextContent('"done":10'),
    );
  });

  it("links to the imported incident when done", async () => {
    await uploadAndCheck({
      ...base,
      state: "DONE",
      incidentId: "new-1",
      warnings: ["one file skipped"],
    });

    expect(await screen.findByTestId("open-imported")).toHaveAttribute(
      "href",
      "/incident/new-1/dashboard",
    );
    expect(screen.getByText("one file skipped")).toBeInTheDocument();
  });

  it("continues a failed import with the mode that was chosen", async () => {
    confirm.mockResolvedValueOnce({ ...base, state: "FAILED", errorCode: "INTERNAL_ERROR" });
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    await act(async () => fireEvent.click(screen.getByTestId("confirm-import")));
    confirm.mockResolvedValueOnce({ ...base, state: "DONE", incidentId: "new-1" });
    await act(async () => fireEvent.click(await screen.findByTestId("retry-import")));

    expect(confirm).toHaveBeenLastCalledWith(
      expect.objectContaining({ id: "imp-1", mode: "COPY" }),
    );
  });

  it("discards the file when the person cancels", async () => {
    discard.mockResolvedValue(undefined);
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    await act(async () => fireEvent.click(screen.getByText("incidentTransfer.cancel")));

    expect(discard).toHaveBeenCalledWith({ id: "imp-1" });
    expect(screen.getByTestId("import-file")).toBeInTheDocument();
  });
});

describe("Import file choice", () => {
  it("shows the chosen file and accepts only .sitrep files", async () => {
    render(<Import />);
    const input = screen.getByTestId("import-file");

    await act(async () =>
      fireEvent.change(input, { target: { files: [new File(["x"], "notes.txt")] } }),
    );
    expect(screen.getByText("incidentTransfer.notABundle")).toBeInTheDocument();
    expect(screen.getByTestId("start-upload")).toBeDisabled();

    await act(async () =>
      fireEvent.change(input, { target: { files: [new File(["x"], "hochwasser.sitrep")] } }),
    );
    expect(screen.queryByText("incidentTransfer.notABundle")).toBeNull();
    expect(screen.getByText(/hochwasser\.sitrep/)).toBeInTheDocument();
    expect(screen.getByTestId("start-upload")).toBeEnabled();
  });
});

describe("Import projecting step", () => {
  it("says the read models are being prepared before it reports done", async () => {
    status.value = { ...base, state: "PROJECTING" };
    await uploadAndCheck(status.value);

    expect(await screen.findByTestId("projecting")).toBeInTheDocument();
    expect(screen.queryByTestId("open-imported")).toBeNull();
  });
});

describe("Import progress bar", () => {
  it("is one bar, and names only the part that is running", async () => {
    status.value = { ...base, state: "IMPORTING", processedEvents: 20, totalEvents: 40 };
    await uploadAndCheck(status.value);

    const bar = await screen.findByRole("progressbar");
    expect(bar).toHaveAttribute("value", "43");
    expect(screen.getByTestId("importing-entries")).toBeInTheDocument();
    expect(screen.queryByText(/incidentTransfer.projecting/)).toBeNull();
  });

  it("holds at the end of the first part while the read models catch up", async () => {
    status.value = { ...base, state: "PROJECTING", processedEvents: 40, totalEvents: 40 };
    await uploadAndCheck(status.value);

    expect(await screen.findByRole("progressbar")).toHaveAttribute("value", "85");
    expect(screen.getByTestId("projecting")).toBeInTheDocument();
  });
});

describe("Import steps", () => {
  const current = (label: string) =>
    screen.getByText(label).closest("li")?.querySelector("[aria-current]");

  it("starts at the upload step", () => {
    render(<Import />);

    expect(current("incidentTransfer.stepUpload")).not.toBeNull();
    expect(current("incidentTransfer.stepReview")).toBeNull();
  });

  it("moves to the review step once the file is checked", async () => {
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    expect(current("incidentTransfer.stepReview")).not.toBeNull();
  });

  it("shows the counts of the file as tiles", async () => {
    await uploadAndCheck(base);

    await screen.findByText("Hochwasser");
    expect(screen.getByText("incidentTransfer.messages").previousSibling).toHaveTextContent("12");
  });
});

describe("Import signature", () => {
  const withSignature = (signature: "VERIFIED" | "UNVERIFIABLE", reason = "") => ({
    ...base,
    preview: {
      ...base.preview!,
      signed: true,
      signature,
      signer: "kanton.example.ch",
      signerKeyId: "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k",
      signatureReason: reason,
    },
  });

  it("says who signed when the signature is verified", async () => {
    await uploadAndCheck(withSignature("VERIFIED"));

    const notice = await screen.findByTestId("signature-verified");
    expect(notice).toHaveTextContent("kanton.example.ch");
    expect(notice).toHaveTextContent("kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k");
    expect(screen.queryByTestId("signature-none")).toBeNull();
  });

  it("warns, with the reason, when the key could not be checked", async () => {
    await uploadAndCheck(withSignature("UNVERIFIABLE", "could not fetch the keys"));

    const notice = await screen.findByTestId("signature-unverifiable");
    expect(notice).toHaveTextContent("kanton.example.ch");
    expect(notice).toHaveTextContent("could not fetch the keys");
  });

  it("warns that an unsigned file has no verifiable origin", async () => {
    await uploadAndCheck(base);

    expect(await screen.findByTestId("signature-none")).toBeInTheDocument();
  });
});

describe("Import signature badge", () => {
  it("titles each outcome, so it reads at a glance", async () => {
    await uploadAndCheck({
      ...base,
      preview: {
        ...base.preview!,
        signed: true,
        signature: "VERIFIED",
        signer: "kanton.example.ch",
      },
    });

    const badge = await screen.findByTestId("signature-verified");
    expect(badge).toHaveTextContent("incidentTransfer.signatureTitleVerified");
    expect(badge.querySelector("svg")).not.toBeNull();
  });

  it("gives an unsigned file a warning icon and title", async () => {
    await uploadAndCheck(base);

    const badge = await screen.findByTestId("signature-none");
    expect(badge).toHaveTextContent("incidentTransfer.signatureTitleNone");
    expect(badge.querySelector("svg")).not.toBeNull();
  });
});

describe("Import notice colours", () => {
  it("colours the icon of each notice like its own box, not like a warning", async () => {
    await uploadAndCheck({ ...base, preview: { ...base.preview!, exists: true } });

    const badge = await screen.findByTestId("notice-exists");
    const circle = badge.querySelector("span[aria-hidden]")!;
    expect(badge.className).toContain("bg-info/10");
    expect(circle.className).toContain("bg-info/20");
    expect(circle.className).not.toContain("warning");
  });
});

describe("Import discard", () => {
  it("tells the person that discarding a failed import also removes the partly imported incident", async () => {
    await uploadAndCheck({ ...base, state: "FAILED", errorCode: "INTERNAL_ERROR" });

    expect(await screen.findByTestId("discard-note")).toHaveTextContent(
      "incidentTransfer.discardNote",
    );
    expect(screen.getByText("incidentTransfer.discard")).toBeInTheDocument();
  });
});

describe("Import discard of a finished incident", () => {
  it("does not promise a removal when the incident was already imported completely", async () => {
    await uploadAndCheck({
      ...base,
      state: "FAILED",
      errorCode: "INTERNAL_ERROR",
      finalized: true,
    });

    expect(await screen.findByTestId("discard-note")).toHaveTextContent(
      "incidentTransfer.finalizedNote",
    );
  });
});
