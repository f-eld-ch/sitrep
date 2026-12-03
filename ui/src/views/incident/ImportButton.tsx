import { faFileImport } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { useBooleanFlagValue } from "@openfeature/react-sdk";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { useMyGlobalRoles } from "api";
import { Button } from "components/ui";

/** Opens the import page. Importing is for system administrators, and still being rolled out. */
function ImportButton() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  // Incident export and import is being rolled out; remove the flag once it is released to everyone.
  const enabled = useBooleanFlagValue("incident-export-import", false);
  const roles = useMyGlobalRoles(!enabled);
  const isSystemAdmin =
    roles.status === "ready" && roles.data.grants.some((g) => g.role === "SYSTEM_ADMIN");

  if (!enabled || !isSystemAdmin) return null;

  return (
    <Button
      type="button"
      variant="primary"
      size="xs"
      rounded
      light
      data-testid="import-button"
      onClick={() => navigate("../import")}
    >
      <FontAwesomeIcon icon={faFileImport} />
      <span>{t("incidentTransfer.importButton")}</span>
    </Button>
  );
}

export default ImportButton;
