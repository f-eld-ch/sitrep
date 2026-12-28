import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { readyResult } from "api/testing/results";
import ImportButton from "./ImportButton";

const flag = vi.hoisted(() => ({ on: true }));
const roles = vi.hoisted(() => ({ value: [] as { role: string }[] }));
const navigate = vi.fn();

vi.mock("@openfeature/react-sdk", () => ({ useBooleanFlagValue: () => flag.on }));
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock("react-router", () => ({ useNavigate: () => navigate }));
vi.mock("api", () => ({ useMyGlobalRoles: () => readyResult({ grants: roles.value }) }));

beforeEach(() => {
  flag.on = true;
  roles.value = [{ role: "SYSTEM_ADMIN" }];
  navigate.mockReset();
});

describe("ImportButton", () => {
  it("opens the import page for a system administrator", () => {
    render(<ImportButton />);

    fireEvent.click(screen.getByTestId("import-button"));
    expect(navigate).toHaveBeenCalledWith("../import");
  });

  it("is hidden for someone who is not a system administrator", () => {
    roles.value = [{ role: "GROUP_ADMIN" }];
    render(<ImportButton />);

    expect(screen.queryByTestId("import-button")).toBeNull();
  });

  it("is hidden while the feature flag is off", () => {
    flag.on = false;
    render(<ImportButton />);

    expect(screen.queryByTestId("import-button")).toBeNull();
  });
});
