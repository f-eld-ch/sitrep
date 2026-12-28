import { faDownload } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { useBooleanFlagValue } from "@openfeature/react-sdk";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { downloadIncidentExport, isApiError } from "api";

/**
 * Export section of the incident editor: downloads the incident as a bundle. Shown to people who
 * may export it (owners and managers) while the feature is rolled out.
 */
function IncidentExportSection({ incidentId }: { incidentId: string }) {
  const { t } = useTranslation();
  // Incident export and import is being rolled out; remove the flag once it is released to everyone.
  const enabled = useBooleanFlagValue("incident-export-import", false);
  const [withAttachments, setWithAttachments] = useState(false);
  const [busy, setBusy] = useState(false);
  const [errorCode, setErrorCode] = useState<string | null>(null);

  if (!enabled) return null;

  const download = async () => {
    setBusy(true);
    setErrorCode(null);
    try {
      await downloadIncidentExport(incidentId, withAttachments);
    } catch (e) {
      setErrorCode(isApiError(e) ? e.code : "UNKNOWN");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      className="mb-4 rounded border border-border bg-bg-elevated p-5 shadow-sm"
      data-testid="export-section"
    >
      <h4 className="mb-2 text-xl font-bold">{t("incidentTransfer.exportTitle")}</h4>
      <p className="mb-3 text-sm">{t("incidentTransfer.exportHelp")}</p>
      <label className="mb-3 flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={withAttachments}
          onChange={(e) => setWithAttachments(e.target.checked)}
        />
        {t("incidentTransfer.exportAttachments")}
      </label>
      <p className="mb-3 text-xs text-fg-muted">{t("incidentTransfer.exportPrivacy")}</p>
      {/* A button, not a link: the export is fetched with a CSRF header (see downloadIncidentExport). */}
      <button
        type="button"
        onClick={download}
        disabled={busy}
        className="inline-flex items-center gap-1.5 rounded border border-border bg-bg-subtle px-3 py-1 text-sm font-medium text-fg hover:bg-border disabled:opacity-60"
        data-testid="export-download"
      >
        <FontAwesomeIcon icon={faDownload} />
        {t("incidentTransfer.exportDownload")}
      </button>
      {errorCode && (
        <p className="mt-2 text-sm text-red-600" role="alert" data-testid="export-error">
          {t(`errors.${errorCode}`)}
        </p>
      )}
    </div>
  );
}

export default IncidentExportSection;
