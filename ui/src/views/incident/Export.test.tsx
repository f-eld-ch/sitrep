import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import IncidentExportSection from "./Export";

const flag = vi.hoisted(() => ({ on: true }));
vi.mock("@openfeature/react-sdk", () => ({ useBooleanFlagValue: () => flag.on }));
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock("api", () => ({
  incidentExportUrl: (id: string, withAttachments: boolean) =>
    `/export/${id}?attachments=${withAttachments}`,
}));

describe("IncidentExportSection", () => {
  it("links to the download and follows the attachments checkbox", () => {
    flag.on = true;
    render(<IncidentExportSection incidentId="inc-1" />);

    const link = screen.getByTestId("export-download");
    expect(link).toHaveAttribute("href", "/export/inc-1?attachments=false");

    fireEvent.click(screen.getByRole("checkbox"));
    expect(link).toHaveAttribute("href", "/export/inc-1?attachments=true");
  });

  it("is hidden while the feature flag is off", () => {
    flag.on = false;
    render(<IncidentExportSection incidentId="inc-1" />);

    expect(screen.queryByTestId("export-section")).toBeNull();
  });
});
