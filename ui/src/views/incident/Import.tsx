import { useBooleanFlagValue } from "@openfeature/react-sdk";
import dayjs from "dayjs";
import { clsx } from "clsx";
import { faFileImport } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { useDropzone } from "react-dropzone";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate } from "react-router";
import {
  type ConfirmImportArgs,
  isApiError,
  useBeginImport,
  useConfirmImport,
  useDiscardImport,
  useImportStatus,
  useIncidents,
  usePreviewImport,
  useUploadImport,
} from "api";
import { Spinner } from "components";
import { Button, Notification, PageTitle } from "components/ui";
import type { ImportMode, ImportPreview, ImportShiftKind, IncidentImport } from "types";

const inputClass =
  "rounded border border-border bg-bg px-2 py-1 text-sm text-fg focus:outline-none focus:ring-1 focus:ring-primary";
const boxClass = "mb-4 rounded border border-border bg-bg-elevated p-5 shadow-sm";

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} kB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function ProgressBar({ value, max }: { value: number; max: number }) {
  return (
    <progress
      className="h-3 w-full overflow-hidden rounded [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-bg-subtle [&::-webkit-progress-value]:bg-primary"
      value={Math.min(value, max)}
      max={Math.max(max, 1)}
    />
  );
}

/** Share of the whole bar that the import of the entries takes; waiting for the read models is the rest. */
const IMPORT_SHARE = 85;

/**
 * One bar for the whole import, in two parts: writing the entries (messages, layers, drawn objects,
 * ...) and waiting until the read models have caught up. The box keeps its size in both parts.
 */
function ImportProgress({ status }: { status: IncidentImport }) {
  const { t } = useTranslation();
  const projecting = status.state === "PROJECTING";
  const written = projecting
    ? 1
    : Math.min(status.processedEvents / Math.max(status.totalEvents, 1), 1);
  const overall = Math.round(written * IMPORT_SHARE);

  return (
    <div data-testid="import-progress">
      <progress
        className={clsx(
          "h-3 w-full overflow-hidden rounded [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-bg-subtle [&::-webkit-progress-value]:bg-primary",
          projecting && "animate-pulse",
        )}
        value={overall}
        max={100}
      />
      <div className="mt-2 flex text-sm">
        <span style={{ width: `${IMPORT_SHARE}%` }} className={clsx(!projecting && "font-bold")}>
          {t("incidentTransfer.importing", {
            done: status.processedEvents,
            total: status.totalEvents,
          })}
        </span>
        <span
          style={{ width: `${100 - IMPORT_SHARE}%` }}
          className={clsx(projecting ? "font-bold" : "text-fg-muted")}
          data-testid={projecting ? "projecting" : undefined}
        >
          {t("incidentTransfer.projecting")}
        </span>
      </div>
    </div>
  );
}

function PreviewSummary({ preview }: { preview: ImportPreview }) {
  const { t } = useTranslation();
  const rows: [string, string][] = [
    [t("incidentTransfer.incidentName"), preview.incidentName],
    [t("incidentTransfer.source"), preview.sourceInstance],
    [t("incidentTransfer.sitrepVersion"), preview.sitrepVersion],
    [t("incidentTransfer.exportedAt"), dayjs(preview.exportedAt).format("LLL")],
    [
      t("incidentTransfer.timeSpan"),
      `${dayjs(preview.firstEventAt).format("LLL")} – ${dayjs(preview.lastEventAt).format("LLL")}`,
    ],
    [t("incidentTransfer.messages"), String(preview.messages)],
    [t("incidentTransfer.layers"), String(preview.layers)],
    [t("incidentTransfer.features"), String(preview.features)],
    [t("incidentTransfer.resources"), String(preview.resources)],
    [t("incidentTransfer.schadenplaetze"), String(preview.schadenplaetze)],
    [
      t("incidentTransfer.attachments"),
      `${preview.attachments} (${formatBytes(preview.attachmentBytes)})`,
    ],
  ];

  return (
    <dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm">
      {rows.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="font-bold">{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  );
}

function Warnings({ warnings }: { warnings: string[] }) {
  const { t } = useTranslation();
  if (warnings.length === 0) return null;

  return (
    <Notification variant="warning" light className="mb-4">
      <strong>{t("incidentTransfer.warnings")}</strong>
      <ul className="list-disc pl-5">
        {warnings.map((w) => (
          <li key={w}>{w}</li>
        ))}
      </ul>
    </Notification>
  );
}

interface OptionsProps {
  preview: ImportPreview;
  busy: boolean;
  onConfirm: (args: {
    mode: ImportMode;
    shiftKind: ImportShiftKind;
    shiftTo?: Date;
    wholeDays: boolean;
    parentId?: string;
  }) => void;
  onCancel: () => void;
}

function ImportOptions({ preview, busy, onConfirm, onCancel }: OptionsProps) {
  const { t } = useTranslation();
  const incidents = useIncidents();
  const [mode, setMode] = useState<ImportMode>("COPY");
  const [shiftKind, setShiftKind] = useState<ImportShiftKind>("NONE");
  const [shiftTo, setShiftTo] = useState("");
  const [wholeDays, setWholeDays] = useState(false);
  const [parentId, setParentId] = useState("");

  const blocked = preview.unsupported.length > 0;
  const effectiveMode: ImportMode = preview.exists ? "COPY" : mode;
  const canShift = effectiveMode === "COPY";
  const shiftTime = shiftTo ? new Date(shiftTo) : undefined;
  const missingTime = canShift && shiftKind === "TO_TIME" && !shiftTime;
  const parents =
    incidents.status === "ready"
      ? incidents.data.incidents.filter((i) => i.parentId === null && i.canWrite && !i.closedAt)
      : [];

  return (
    <div className="flex flex-col gap-4">
      <fieldset>
        <legend className="mb-1 font-bold">{t("incidentTransfer.mode")}</legend>
        <label className="mb-1 flex items-start gap-2 text-sm">
          <input
            type="radio"
            name="mode"
            checked={effectiveMode === "COPY"}
            onChange={() => setMode("COPY")}
          />
          <span>
            {t("incidentTransfer.modeCopy")}
            <span className="block text-xs text-fg-muted">
              {t("incidentTransfer.modeCopyHelp")}
            </span>
          </span>
        </label>
        <label className="flex items-start gap-2 text-sm">
          <input
            type="radio"
            name="mode"
            disabled={preview.exists}
            checked={effectiveMode === "VERBATIM"}
            onChange={() => setMode("VERBATIM")}
          />
          <span>
            {t("incidentTransfer.modeVerbatim")}
            <span className="block text-xs text-fg-muted">
              {t("incidentTransfer.modeVerbatimHelp")}
            </span>
          </span>
        </label>
      </fieldset>

      {canShift && (
        <fieldset>
          <legend className="mb-1 font-bold">{t("incidentTransfer.shift")}</legend>
          <select
            aria-label={t("incidentTransfer.shift")}
            className={inputClass}
            value={shiftKind}
            onChange={(e) => setShiftKind(e.target.value as ImportShiftKind)}
          >
            <option value="NONE">{t("incidentTransfer.shiftNone")}</option>
            <option value="TO_NOW">{t("incidentTransfer.shiftToNow")}</option>
            <option value="TO_TIME">{t("incidentTransfer.shiftToTime")}</option>
          </select>
          {shiftKind === "TO_TIME" && (
            <input
              type="datetime-local"
              className={`${inputClass} ml-2`}
              value={shiftTo}
              onChange={(e) => setShiftTo(e.target.value)}
            />
          )}
          {shiftKind !== "NONE" && (
            <label className="mt-2 flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={wholeDays}
                onChange={(e) => setWholeDays(e.target.checked)}
              />
              {t("incidentTransfer.wholeDays")}
            </label>
          )}
        </fieldset>
      )}

      <label className="flex flex-col gap-1 text-sm">
        <span className="font-bold">{t("incidentTransfer.parent")}</span>
        <select
          className={inputClass}
          value={parentId}
          onChange={(e) => setParentId(e.target.value)}
        >
          <option value="">{t("incidentTransfer.parentNone")}</option>
          {parents.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>

      <div className="flex gap-2">
        <Button
          type="button"
          variant="success"
          disabled={busy || blocked || missingTime}
          data-testid="confirm-import"
          onClick={() =>
            onConfirm({
              mode: effectiveMode,
              shiftKind: canShift ? shiftKind : "NONE",
              shiftTo: canShift && shiftKind === "TO_TIME" ? shiftTime : undefined,
              wholeDays: canShift && shiftKind !== "NONE" && wholeDays,
              parentId: parentId || undefined,
            })
          }
        >
          {t("incidentTransfer.confirm")}
        </Button>
        <Button type="button" variant="light" disabled={busy} onClick={onCancel}>
          {t("incidentTransfer.cancel")}
        </Button>
      </div>
    </div>
  );
}

/** The page that imports an incident from a bundle: upload, check, choose options, import. */
function Import() {
  const { t } = useTranslation();
  // Incident export and import is being rolled out; remove the flag once it is released to everyone.
  const enabled = useBooleanFlagValue("incident-export-import", false);

  const [file, setFile] = useState<File | null>(null);
  const [current, setCurrent] = useState<IncidentImport | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [step, setStep] = useState<"choose" | "checking">("choose");
  // What was chosen at confirm, so that continuing an interrupted import keeps its mode.
  const [lastArgs, setLastArgs] = useState<Omit<ConfirmImportArgs, "id"> | null>(null);

  const [rejected, setRejected] = useState(false);
  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    multiple: false,
    disabled: step === "checking",
    // Bundles have no registered media type, so the extension decides.
    accept: { "application/octet-stream": [".sitrep"] },
    onDrop: (accepted, rejections) => {
      setRejected(rejections.length > 0);
      if (accepted.length > 0) setFile(accepted[0]);
    },
  });

  const [begin] = useBeginImport();
  const [upload, uploadState] = useUploadImport();
  const [preview] = usePreviewImport();
  const [confirm, confirmState] = useConfirmImport();
  const [discard] = useDiscardImport();

  // While the server works (writing, then waiting for the read models) the status is polled; the
  // polled copy is newer than the one the confirm call returned.
  const working = current?.state === "IMPORTING" || current?.state === "PROJECTING";
  const polled = useImportStatus(current?.id, working);
  const status = polled.status === "ready" && working ? polled.data.import : current;

  if (!enabled) return <Navigate to="../list" replace />;

  const reset = () => {
    setFile(null);
    setCurrent(null);
    setLastArgs(null);
    setError(null);
    setStep("choose");
  };

  const fail = (e: unknown) => setError(e instanceof Error ? e : new Error(String(e)));

  const start = async () => {
    if (!file) return;
    setError(null);
    setStep("checking");

    try {
      const begun = await begin();
      setCurrent(begun);
      await upload({ id: begun.id, file });
      setCurrent(await preview({ id: begun.id }));
    } catch (e) {
      fail(e);
      setStep("choose");
    }
  };

  const discardAndReset = async () => {
    if (current) await discard({ id: current.id }).catch(() => undefined);
    reset();
  };

  const runImport = async (args: Omit<ConfirmImportArgs, "id">) => {
    if (!current) return;
    setError(null);
    setLastArgs(args);

    try {
      setCurrent(await confirm({ id: current.id, ...args }));
    } catch (e) {
      fail(e);
    }
  };

  const errorText = (e: Error) => (isApiError(e) ? t(`errors.${e.code}`) : e.message);

  return (
    <div>
      <PageTitle>{t("incidentTransfer.importTitle")}</PageTitle>
      {error && (
        <Notification variant="danger" className="mb-4">
          {errorText(error)}
        </Notification>
      )}

      {!status && (
        <div className={boxClass}>
          <p className="mb-3 text-sm">{t("incidentTransfer.importIntro")}</p>
          <div className="mb-3 text-sm">
            <span className="mb-1 block font-bold">{t("incidentTransfer.chooseFile")}</span>
            <div
              {...getRootProps()}
              className={clsx(
                "flex w-full cursor-pointer items-center gap-2 rounded border-2 border-dashed px-3 py-4 transition-colors",
                isDragActive ? "border-info bg-info/10" : "border-border",
              )}
            >
              <input
                {...getInputProps()}
                data-testid="import-file"
                aria-label={t("incidentTransfer.chooseFile")}
              />
              <FontAwesomeIcon icon={faFileImport} className="text-fg-muted" />
              <span className="text-fg-muted">
                {isDragActive
                  ? t("incidentTransfer.dropHere")
                  : file
                    ? `${file.name} (${formatBytes(file.size)})`
                    : t("incidentTransfer.dropOrChoose")}
              </span>
            </div>
            {rejected && (
              <p className="mt-1 text-xs text-danger">{t("incidentTransfer.notABundle")}</p>
            )}
          </div>
          <Button
            type="button"
            variant="primary"
            disabled={!file || step === "checking"}
            data-testid="start-upload"
            onClick={() => void start()}
          >
            {t("incidentTransfer.startUpload")}
          </Button>
        </div>
      )}

      {!status && step === "checking" && (
        <div className={boxClass}>
          <p className="mb-2 text-sm">
            {t("incidentTransfer.uploading", {
              percent: file ? Math.round((uploadState.uploaded / Math.max(file.size, 1)) * 100) : 0,
            })}
          </p>
          <ProgressBar value={uploadState.uploaded} max={file?.size ?? 0} />
        </div>
      )}

      {status && ["UPLOADING", "UPLOADED"].includes(status.state) && (
        <div className={boxClass}>
          <p className="mb-2 text-sm">{t("incidentTransfer.checking")}</p>
          <Spinner />
        </div>
      )}

      {status?.state === "READY" && status.preview && (
        <div className={boxClass}>
          <h4 className="mb-3 text-xl font-bold">{t("incidentTransfer.previewTitle")}</h4>
          <PreviewSummary preview={status.preview} />
          {!status.preview.signed && (
            <Notification variant="warning" light className="mt-3">
              {t("incidentTransfer.unsigned")}
            </Notification>
          )}
          {status.preview.unsupported.length > 0 && (
            <Notification variant="danger" light className="mt-3">
              {t("incidentTransfer.unsupported", { types: status.preview.unsupported.join(", ") })}
            </Notification>
          )}
          {status.preview.exists && (
            <Notification variant="info" light className="mt-3">
              {t("incidentTransfer.exists")}
            </Notification>
          )}
          <div className="mt-4">
            <ImportOptions
              preview={status.preview}
              busy={confirmState.loading}
              onConfirm={(args) => void runImport(args)}
              onCancel={() => void discardAndReset()}
            />
          </div>
        </div>
      )}

      {(status?.state === "IMPORTING" || status?.state === "PROJECTING") && (
        <div className={boxClass}>
          <ImportProgress status={status} />
        </div>
      )}

      {status?.state === "DONE" && (
        <div className={boxClass}>
          <Notification variant="success" light className="mb-3">
            {t("incidentTransfer.done")}
          </Notification>
          <Warnings warnings={status.warnings} />
          <div className="flex gap-2">
            {status.incidentId && (
              <Link
                to={`/incident/${status.incidentId}/dashboard`}
                className="rounded bg-primary px-3 py-1 text-sm font-medium text-white"
                data-testid="open-imported"
              >
                {t("incidentTransfer.openIncident")}
              </Link>
            )}
            <Button type="button" variant="light" onClick={reset}>
              {t("incidentTransfer.importAnother")}
            </Button>
          </div>
        </div>
      )}

      {(status?.state === "FAILED" || status?.state === "INTERRUPTED") && (
        <div className={boxClass}>
          <Notification variant="danger" light className="mb-3">
            {status.state === "INTERRUPTED"
              ? t("incidentTransfer.interrupted")
              : t("incidentTransfer.failed")}
            {status.errorCode && ` ${t(`errors.${status.errorCode}`, { defaultValue: "" })}`}
          </Notification>
          {status.errorMessage && (
            <p className="mb-3 text-xs text-fg-muted">{status.errorMessage}</p>
          )}
          <Warnings warnings={status.warnings} />
          <div className="flex gap-2">
            <Button
              type="button"
              variant="primary"
              disabled={confirmState.loading}
              data-testid="retry-import"
              onClick={() => void runImport(lastArgs ?? { mode: "COPY" })}
            >
              {t("incidentTransfer.retry")}
            </Button>
            <Button type="button" variant="light" onClick={() => void discardAndReset()}>
              {t("incidentTransfer.discard")}
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}

export default Import;
