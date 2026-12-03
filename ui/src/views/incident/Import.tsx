import { useBooleanFlagValue } from "@openfeature/react-sdk";
import dayjs from "dayjs";
import { clsx } from "clsx";
import {
  faArrowRight,
  faCheck,
  faCircleCheck,
  faCircleExclamation,
  faCircleInfo,
  faCircleQuestion,
  faCloudArrowUp,
  faFileImport,
  faShieldHalved,
  faTriangleExclamation,
} from "@fortawesome/free-solid-svg-icons";
import type { IconDefinition } from "@fortawesome/fontawesome-svg-core";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { useDropzone } from "react-dropzone";
import { type ReactNode, useState } from "react";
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
import { useAnimatedNumber, useCreep } from "./useAnimatedNumber";
import type { ImportMode, ImportPreview, ImportShiftKind, IncidentImport } from "types";

const inputClass =
  "rounded border border-border bg-bg px-2 py-1 text-sm text-fg focus:outline-none focus:ring-1 focus:ring-primary";
const boxClass = "mb-4 rounded-lg border border-border bg-bg-elevated p-6 shadow-sm";
const optionClass =
  "flex cursor-pointer items-start gap-3 rounded-lg border border-border p-3 text-sm transition-colors has-[:checked]:border-primary has-[:checked]:bg-primary/5 has-[:disabled]:cursor-not-allowed has-[:disabled]:opacity-50";

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} kB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

type StepName = "upload" | "review" | "import" | "done";
const STEPS: Exclude<StepName, "done">[] = ["upload", "review", "import"];

/** Where the person is: upload, review what the file holds, import. */
function Stepper({ active }: { active: StepName }) {
  const { t } = useTranslation();
  const index = active === "done" ? STEPS.length : STEPS.indexOf(active);

  return (
    <ol
      className="mb-6 flex items-center gap-2 text-sm"
      aria-label={t("incidentTransfer.importTitle")}
    >
      {STEPS.map((name, i) => {
        const complete = i < index;
        const current = i === index;

        return (
          <li key={name} className="flex flex-1 items-center gap-2 last:flex-none">
            <span
              className={clsx(
                "flex h-7 w-7 shrink-0 items-center justify-center rounded-full border text-xs font-bold",
                complete && "border-success bg-success text-white",
                current && "border-primary bg-primary text-white",
                !complete && !current && "border-border bg-bg text-fg-muted",
              )}
              aria-current={current ? "step" : undefined}
            >
              {complete ? <FontAwesomeIcon icon={faCheck} /> : i + 1}
            </span>
            <span className={clsx(current ? "font-bold" : "text-fg-muted")}>
              {t(`incidentTransfer.step${name[0].toUpperCase()}${name.slice(1)}`)}
            </span>
            {i < STEPS.length - 1 && (
              <span className={clsx("h-px flex-1", complete ? "bg-success" : "bg-border")} />
            )}
          </li>
        );
      })}
    </ol>
  );
}

/** A centred card for work in progress: big figure, one bar, and what is happening right now. */
function ProgressPanel(props: { percent: number | null; detail: string; detailTestId?: string }) {
  const { percent, detail, detailTestId } = props;
  // The server reports in steps; the bar runs between them instead of jumping.
  const shown = useAnimatedNumber(percent ?? 0);

  return (
    <div className="flex min-h-56 flex-col items-center justify-center gap-4 text-center">
      <div className="text-5xl font-bold text-primary tabular-nums">
        {percent === null ? <Spinner /> : `${Math.round(shown)} %`}
      </div>
      <progress
        className="h-2.5 w-full max-w-md overflow-hidden rounded-full [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-bg-subtle [&::-webkit-progress-value]:bg-primary"
        value={percent === null ? undefined : shown}
        max={100}
      />
      <p className="text-sm text-fg-muted" data-testid={detailTestId}>
        {detail}
      </p>
    </div>
  );
}

/** Share of the whole bar that the import of the entries takes; the server processing is the rest. */
const IMPORT_SHARE = 85;

/** How far the bar creeps (about a point a second) while the server processes the result; it never reaches the end by itself. */
const IMPORT_CEILING = 99;

/**
 * One bar for the whole import, in two parts: writing the entries (messages, layers, drawn objects,
 * ...) and the server processing the result. A line under it names the part that is running.
 */
function ImportProgress({ status }: { status: IncidentImport }) {
  const { t } = useTranslation();
  const projecting = status.state === "PROJECTING";
  const written = projecting
    ? 1
    : Math.min(status.processedEvents / Math.max(status.totalEvents, 1), 1);
  // While the server processes the result nobody can say how long it takes, so the bar creeps on
  // from the end of the first part, a point a second, and does not stand still.
  const percent = useCreep(Math.round(written * IMPORT_SHARE), IMPORT_CEILING, projecting);

  return (
    <div data-testid="import-progress">
      <ProgressPanel
        percent={percent}
        detailTestId={projecting ? "projecting" : "importing-entries"}
        detail={
          projecting
            ? t("incidentTransfer.projecting")
            : t("incidentTransfer.importing", {
                done: status.processedEvents,
                total: status.totalEvents,
              })
        }
      />
    </div>
  );
}

const BADGE_TONES = {
  success: { box: "bg-success/10", icon: "bg-success/20 text-success" },
  warning: { box: "bg-warning/15", icon: "bg-warning/30 text-ink dark:text-warning" },
  info: { box: "bg-info/10", icon: "bg-info/20 text-info" },
  danger: { box: "bg-danger/10", icon: "bg-danger/20 text-danger" },
} as const;

/** A notice with an icon badge, a title and the details. */
function NoticeBadge(props: {
  tone: keyof typeof BADGE_TONES;
  icon: IconDefinition;
  title: string;
  testId: string;
  children: ReactNode;
}) {
  const { tone, icon, title, testId, children } = props;

  return (
    <div
      className={clsx("mt-4 flex items-start gap-3 rounded-lg p-3 text-sm", BADGE_TONES[tone].box)}
      data-testid={testId}
    >
      <span
        className={clsx(
          "flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-lg",
          BADGE_TONES[tone].icon,
        )}
        aria-hidden="true"
      >
        <FontAwesomeIcon icon={icon} />
      </span>
      <div className="min-w-0">
        <p className="font-bold">{title}</p>
        {children}
      </div>
    </div>
  );
}

/** Who signed the file, and whether that could be checked. */
function SignatureNotice({ preview }: { preview: ImportPreview }) {
  const { t } = useTranslation();

  if (preview.signature === "VERIFIED") {
    return (
      <NoticeBadge
        tone="success"
        icon={faShieldHalved}
        title={t("incidentTransfer.signatureTitleVerified")}
        testId="signature-verified"
      >
        <p>{t("incidentTransfer.signatureVerified", { signer: preview.signer })}</p>
        <p className="mt-1 font-mono text-xs break-all text-fg-muted">
          {t("incidentTransfer.signatureKey")}: {preview.signerKeyId}
        </p>
      </NoticeBadge>
    );
  }

  if (preview.signature === "UNVERIFIABLE") {
    return (
      <NoticeBadge
        tone="warning"
        icon={faCircleQuestion}
        title={t("incidentTransfer.signatureTitleUnverifiable")}
        testId="signature-unverifiable"
      >
        <p>{t("incidentTransfer.signatureUnverifiable", { signer: preview.signer })}</p>
        {preview.signatureReason && (
          <p className="mt-1 text-xs wrap-break-word text-fg-muted">{preview.signatureReason}</p>
        )}
      </NoticeBadge>
    );
  }

  return (
    <NoticeBadge
      tone="warning"
      icon={faTriangleExclamation}
      title={t("incidentTransfer.signatureTitleNone")}
      testId="signature-none"
    >
      <p>{t("incidentTransfer.unsigned")}</p>
    </NoticeBadge>
  );
}

function PreviewSummary({ preview }: { preview: ImportPreview }) {
  const { t } = useTranslation();
  const stats: [string, string][] = [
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
  const meta: [string, string][] = [
    [t("incidentTransfer.source"), preview.sourceInstance],
    [t("incidentTransfer.sitrepVersion"), preview.sitrepVersion],
    [t("incidentTransfer.exportedAt"), dayjs(preview.exportedAt).format("LLL")],
    [
      t("incidentTransfer.timeSpan"),
      `${dayjs(preview.firstEventAt).format("LLL")} – ${dayjs(preview.lastEventAt).format("LLL")}`,
    ],
  ];

  return (
    <div>
      <p className="mb-1 text-xs tracking-wide text-fg-muted uppercase">
        {t("incidentTransfer.incidentName")}
      </p>
      <h4 className="mb-4 text-2xl font-bold">{preview.incidentName}</h4>
      <div className="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
        {stats.map(([label, value]) => (
          <div key={label} className="rounded-lg border border-border bg-bg-subtle px-3 py-2">
            <div className="text-xl font-bold tabular-nums">{value}</div>
            <div className="text-xs text-fg-muted">{label}</div>
          </div>
        ))}
      </div>
      <dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm">
        {meta.map(([label, value]) => (
          <div key={label} className="contents">
            <dt className="text-fg-muted">{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
    </div>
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
    <div className="flex flex-col gap-5">
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-2 font-bold">{t("incidentTransfer.mode")}</legend>
        <label className={optionClass}>
          <input
            type="radio"
            name="mode"
            className="mt-1"
            checked={effectiveMode === "COPY"}
            onChange={() => setMode("COPY")}
          />
          <span className="font-medium">
            {t("incidentTransfer.modeCopy")}
            <span className="block text-xs font-normal text-fg-muted">
              {t("incidentTransfer.modeCopyHelp")}
            </span>
          </span>
        </label>
        <label className={optionClass}>
          <input
            type="radio"
            name="mode"
            className="mt-1"
            disabled={preview.exists}
            checked={effectiveMode === "VERBATIM"}
            onChange={() => setMode("VERBATIM")}
          />
          <span className="font-medium">
            {t("incidentTransfer.modeVerbatim")}
            <span className="block text-xs font-normal text-fg-muted">
              {t("incidentTransfer.modeVerbatimHelp")}
            </span>
          </span>
        </label>
      </fieldset>

      {canShift && (
        <fieldset>
          <legend className="mb-2 font-bold">{t("incidentTransfer.shift")}</legend>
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

      <div className="flex gap-2 border-t border-border pt-4">
        <Button
          type="button"
          variant="success"
          size="md"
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
        <Button type="button" variant="light" size="md" disabled={busy} onClick={onCancel}>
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
  const [runs, setRuns] = useState(0);
  const polled = useImportStatus(current?.id, working, runs);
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
    setRuns((n) => n + 1);

    try {
      setCurrent(await confirm({ id: current.id, ...args }));
    } catch (e) {
      fail(e);
    }
  };

  const errorText = (e: Error) => (isApiError(e) ? t(`errors.${e.code}`) : e.message);

  const activeStep: StepName = (() => {
    if (!status) return "upload";
    switch (status.state) {
      case "READY":
        return "review";
      case "DONE":
        return "done";
      case "UPLOADING":
      case "UPLOADED":
        return "upload";
      default:
        return "import";
    }
  })();

  return (
    <div className="mx-auto max-w-3xl">
      <PageTitle>{t("incidentTransfer.importTitle")}</PageTitle>
      <Stepper active={activeStep} />

      {error && (
        <Notification variant="danger" className="mb-4">
          {errorText(error)}
        </Notification>
      )}

      {!status && step === "choose" && (
        <div className={boxClass}>
          <p className="mb-4 text-sm text-fg-muted">{t("incidentTransfer.importIntro")}</p>
          <div
            {...getRootProps()}
            className={clsx(
              "flex w-full cursor-pointer flex-col items-center gap-3 rounded-lg border-2 border-dashed px-6 py-10 text-center transition-colors",
              isDragActive
                ? "border-primary bg-primary/10"
                : file
                  ? "border-success bg-success/5"
                  : "border-border hover:border-primary hover:bg-bg-subtle",
            )}
          >
            <input
              {...getInputProps()}
              data-testid="import-file"
              aria-label={t("incidentTransfer.chooseFile")}
            />
            <span
              className={clsx(
                "flex h-14 w-14 items-center justify-center rounded-full text-2xl",
                file ? "bg-success/15 text-success" : "bg-primary/10 text-primary",
              )}
            >
              <FontAwesomeIcon icon={file ? faFileImport : faCloudArrowUp} />
            </span>
            {file ? (
              <>
                <span className="font-bold">{file.name}</span>
                <span className="text-sm text-fg-muted">
                  {formatBytes(file.size)} · {t("incidentTransfer.chooseAnother")}
                </span>
              </>
            ) : (
              <span className="text-fg-muted">
                {isDragActive ? t("incidentTransfer.dropHere") : t("incidentTransfer.dropOrChoose")}
              </span>
            )}
          </div>
          {rejected && (
            <p className="mt-2 text-xs text-danger">{t("incidentTransfer.notABundle")}</p>
          )}
          <div className="mt-4 flex justify-end">
            <Button
              type="button"
              variant="primary"
              size="md"
              disabled={!file}
              data-testid="start-upload"
              onClick={() => void start()}
            >
              {t("incidentTransfer.startUpload")}
              <FontAwesomeIcon icon={faArrowRight} />
            </Button>
          </div>
        </div>
      )}

      {!status && step === "checking" && (
        <div className={boxClass}>
          <ProgressPanel
            percent={file ? Math.round((uploadState.uploaded / Math.max(file.size, 1)) * 100) : 0}
            detail={t("incidentTransfer.uploading", {
              percent: file ? Math.round((uploadState.uploaded / Math.max(file.size, 1)) * 100) : 0,
            })}
          />
        </div>
      )}

      {status && ["UPLOADING", "UPLOADED"].includes(status.state) && (
        <div className={boxClass}>
          <ProgressPanel percent={null} detail={t("incidentTransfer.checking")} />
        </div>
      )}

      {status?.state === "READY" && status.preview && (
        <div className={boxClass}>
          <h4 className="mb-4 text-sm font-bold tracking-wide text-fg-muted uppercase">
            {t("incidentTransfer.previewTitle")}
          </h4>
          <PreviewSummary preview={status.preview} />
          <SignatureNotice preview={status.preview} />
          {status.preview.unsupported.length > 0 && (
            <NoticeBadge
              tone="danger"
              icon={faCircleExclamation}
              title={t("incidentTransfer.unsupportedTitle")}
              testId="notice-unsupported"
            >
              <p>
                {t("incidentTransfer.unsupported", {
                  types: status.preview.unsupported.join(", "),
                })}
              </p>
            </NoticeBadge>
          )}
          {status.preview.exists && (
            <NoticeBadge
              tone="info"
              icon={faCircleInfo}
              title={t("incidentTransfer.existsTitle")}
              testId="notice-exists"
            >
              <p>{t("incidentTransfer.exists")}</p>
            </NoticeBadge>
          )}
          <div className="mt-6 border-t border-border pt-5">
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
          <div className="flex min-h-40 flex-col items-center justify-center gap-4 text-center">
            <FontAwesomeIcon icon={faCircleCheck} className="text-5xl text-success" />
            <p className="text-lg font-bold">{t("incidentTransfer.done")}</p>
            <Warnings warnings={status.warnings} />
            <div className="flex gap-2">
              {status.incidentId && (
                <Link
                  to={`/incident/${status.incidentId}/dashboard`}
                  className="inline-flex h-9 items-center rounded bg-primary px-4 text-base font-medium text-white"
                  data-testid="open-imported"
                >
                  {t("incidentTransfer.openIncident")}
                </Link>
              )}
              <Button type="button" variant="light" size="md" onClick={reset}>
                {t("incidentTransfer.importAnother")}
              </Button>
            </div>
          </div>
        </div>
      )}

      {(status?.state === "FAILED" || status?.state === "INTERRUPTED") && (
        <div className={boxClass}>
          <div className="flex min-h-40 flex-col items-center justify-center gap-3 text-center">
            <FontAwesomeIcon icon={faCircleExclamation} className="text-5xl text-danger" />
            <p className="text-lg font-bold">
              {status.state === "INTERRUPTED"
                ? t("incidentTransfer.interrupted")
                : t("incidentTransfer.failed")}
            </p>
            {status.errorCode && (
              <p className="text-sm">{t(`errors.${status.errorCode}`, { defaultValue: "" })}</p>
            )}
            {status.errorMessage && <p className="text-xs text-fg-muted">{status.errorMessage}</p>}
            <Warnings warnings={status.warnings} />
            <p className="max-w-md text-xs text-fg-muted" data-testid="discard-note">
              {t(
                status.finalized
                  ? "incidentTransfer.finalizedNote"
                  : "incidentTransfer.discardNote",
              )}
            </p>
            <div className="flex gap-2">
              <Button
                type="button"
                variant="primary"
                size="md"
                disabled={confirmState.loading}
                data-testid="retry-import"
                onClick={() => void runImport(lastArgs ?? { mode: "COPY" })}
              >
                {t("incidentTransfer.retry")}
              </Button>
              <Button
                type="button"
                variant="light"
                size="md"
                onClick={() => void discardAndReset()}
              >
                {t("incidentTransfer.discard")}
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Import;
