import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import IncidentExportSection from "./Export";

const flag = vi.hoisted(() => ({ on: true }));
const download = vi.hoisted(() => vi.fn());
vi.mock("@openfeature/react-sdk", () => ({ useBooleanFlagValue: () => flag.on }));
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock("api", () => ({
  downloadIncidentExport: download,
  isApiError: (e: unknown) => typeof e === "object" && e !== null && "code" in e,
}));

describe("IncidentExportSection", () => {
  beforeEach(() => {
    flag.on = true;
    download.mockReset();
  });

  it("downloads the incident and follows the attachments checkbox", async () => {
    download.mockResolvedValue(undefined);
    render(<IncidentExportSection incidentId="inc-1" />);

    fireEvent.click(screen.getByTestId("export-download"));
    await waitFor(() => expect(download).toHaveBeenCalledWith("inc-1", false));

    fireEvent.click(screen.getByRole("checkbox"));
    fireEvent.click(screen.getByTestId("export-download"));
    await waitFor(() => expect(download).toHaveBeenLastCalledWith("inc-1", true));
    expect(screen.queryByTestId("export-error")).toBeNull();
  });

  it("shows why the download failed", async () => {
    download.mockRejectedValue({ code: "FORBIDDEN" });
    render(<IncidentExportSection incidentId="inc-1" />);

    fireEvent.click(screen.getByTestId("export-download"));

    expect(await screen.findByTestId("export-error")).toHaveTextContent("errors.FORBIDDEN");
  });

  it("is hidden while the feature flag is off", () => {
    flag.on = false;
    render(<IncidentExportSection incidentId="inc-1" />);

    expect(screen.queryByTestId("export-section")).toBeNull();
  });
});
