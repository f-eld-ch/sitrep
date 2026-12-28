import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../errors";
import { downloadIncidentExport, incidentExportUrl, uploadBundle } from "./upload";

interface Reply {
  status: number;
  body?: unknown;
  /** Fail on the network instead of answering. */
  networkError?: boolean;
}

const requests: { url: string; size: number; headers: Record<string, string> }[] = [];
let replies: Reply[] = [];

class FakeXhr {
  status = 0;
  responseText = "";
  withCredentials = false;
  upload: { onprogress: ((e: { loaded: number }) => void) | null } = { onprogress: null };
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  private url = "";
  private headers: Record<string, string> = {};

  open(_method: string, url: string) {
    this.url = url;
  }

  setRequestHeader(name: string, value: string) {
    this.headers[name] = value;
  }

  send(chunk: Blob) {
    requests.push({ url: this.url, size: chunk.size, headers: this.headers });
    const reply = replies.shift() ?? { status: 200, body: { size: chunk.size } };
    queueMicrotask(() => {
      if (reply.networkError) return this.onerror?.();
      this.upload.onprogress?.({ loaded: chunk.size });
      this.status = reply.status;
      this.responseText = reply.body === undefined ? "" : JSON.stringify(reply.body);
      this.onload?.();
    });
  }
}

beforeEach(() => {
  requests.length = 0;
  replies = [];
  vi.stubGlobal("XMLHttpRequest", FakeXhr);
});

afterEach(() => vi.unstubAllGlobals());

const file = (size: number) => new Blob([new Uint8Array(size)]);

describe("uploadBundle", () => {
  it("sends the file in chunks, each at the offset the server reached", async () => {
    replies = [
      { status: 200, body: { size: 4 } },
      { status: 200, body: { size: 8 } },
      { status: 200, body: { size: 10 } },
    ];
    const progress: number[] = [];

    await uploadBundle("imp-1", file(10), (n) => progress.push(n), 4);

    expect(requests.map((r) => r.url)).toEqual([
      "/api/v2/incidents/import/imp-1?offset=0",
      "/api/v2/incidents/import/imp-1?offset=4",
      "/api/v2/incidents/import/imp-1?offset=8",
    ]);
    expect(requests.map((r) => r.size)).toEqual([4, 4, 2]);
    expect(requests[0].headers["X-Sitrep-Upload"]).toBe("1");
    expect(progress.at(-1)).toBe(10);
  });

  it("continues from the size the server reports after a chunk at the wrong offset", async () => {
    replies = [
      { status: 200, body: { size: 4 } },
      { status: 409, body: { size: 6 } },
      { status: 200, body: { size: 10 } },
    ];

    await uploadBundle("imp-1", file(10), () => {}, 4);

    expect(requests.map((r) => r.url.split("=")[1])).toEqual(["0", "4", "6"]);
  });

  it("sends a chunk again after a network failure, and gives up after a few", async () => {
    replies = [
      { status: 0, networkError: true },
      { status: 200, body: { size: 3 } },
    ];
    await uploadBundle("imp-1", file(3), () => {}, 8);
    expect(requests).toHaveLength(2);

    requests.length = 0;
    replies = Array.from({ length: 5 }, () => ({ status: 0, networkError: true }));
    await expect(uploadBundle("imp-1", file(3), () => {}, 8)).rejects.toMatchObject({
      code: "NETWORK_ERROR",
    });
  });

  it.each([
    [413, "IMPORT_TOO_LARGE"],
    [403, "FORBIDDEN"],
    [404, "NOT_FOUND"],
    [501, "NOT_SUPPORTED"],
  ])("maps status %i to %s without retrying", async (status, code) => {
    replies = [{ status, body: { error: "x" } }];

    await expect(uploadBundle("imp-1", file(3), () => {}, 8)).rejects.toMatchObject({ code });
    expect(requests).toHaveLength(1);
  });

  it("still makes one request for an empty file", async () => {
    await uploadBundle("imp-1", file(0), () => {}, 8);

    expect(requests).toHaveLength(1);
  });

  it("raises ApiError", async () => {
    replies = [{ status: 400, body: { error: "bad" } }];

    await expect(uploadBundle("imp-1", file(1), () => {}, 8)).rejects.toBeInstanceOf(ApiError);
  });
});

describe("incidentExportUrl", () => {
  it("names the incident and whether attachments are included", () => {
    expect(incidentExportUrl("inc-1", true)).toBe(
      "/api/v2/incidents/inc-1/export?attachments=true",
    );
    expect(incidentExportUrl("inc-1", false)).toBe(
      "/api/v2/incidents/inc-1/export?attachments=false",
    );
  });
});

describe("downloadIncidentExport", () => {
  const fetchMock = vi.fn();
  const clicked: { href: string; download: string }[] = [];

  beforeEach(() => {
    fetchMock.mockReset();
    clicked.length = 0;
    vi.stubGlobal("fetch", fetchMock);
    URL.createObjectURL = vi.fn(() => "blob:bundle");
    URL.revokeObjectURL = vi.fn();
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clicked.push({ href: this.href, download: this.download });
    });
  });

  it("fetches with the CSRF header and saves the bundle", async () => {
    fetchMock.mockResolvedValue(new Response("bundle-bytes", { status: 200 }));

    await downloadIncidentExport("inc-1", true);

    expect(fetchMock).toHaveBeenCalledWith("/api/v2/incidents/inc-1/export?attachments=true", {
      credentials: "same-origin",
      headers: { "X-Sitrep-Upload": "1" },
    });
    expect(clicked).toEqual([{ href: "blob:bundle", download: "incident-inc-1.sitrep" }]);
  });

  it("raises ApiError for a refused export without saving anything", async () => {
    fetchMock.mockResolvedValue(new Response('{"error":"nope"}', { status: 403 }));

    await expect(downloadIncidentExport("inc-1", false)).rejects.toMatchObject({
      code: "FORBIDDEN",
    });
    expect(clicked).toEqual([]);
  });

  it("raises NETWORK_ERROR when the server cannot be reached", async () => {
    fetchMock.mockRejectedValue(new TypeError("failed"));

    await expect(downloadIncidentExport("inc-1", false)).rejects.toMatchObject({
      code: "NETWORK_ERROR",
    });
  });

  it("raises NETWORK_ERROR when the connection breaks while the body is read", async () => {
    const body = new ReadableStream({
      start(controller) {
        controller.error(new TypeError("network error"));
      },
    });
    fetchMock.mockResolvedValue(new Response(body, { status: 200 }));

    await expect(downloadIncidentExport("inc-1", true)).rejects.toMatchObject({
      code: "NETWORK_ERROR",
    });
    expect(clicked).toEqual([]);
  });
});
