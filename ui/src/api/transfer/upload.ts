import { ApiError } from "../errors";

/** Chunks stay well below the 30 MB request limit of a typical ingress. */
export const CHUNK_SIZE = 8 * 1024 * 1024;
const MAX_RETRIES = 3;

interface ChunkResult {
  status: number;
  body: { size?: number; error?: string };
}

/** Sends one chunk with XHR, because fetch cannot report upload progress. */
function sendChunk(
  id: string,
  offset: number,
  chunk: Blob,
  onProgress: (loaded: number) => void,
): Promise<ChunkResult> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("PUT", `/api/v2/incidents/import/${id}?offset=${offset}`);
    xhr.withCredentials = true;
    xhr.setRequestHeader("X-Sitrep-Upload", "1");
    xhr.upload.onprogress = (e) => onProgress(e.loaded);
    xhr.onerror = () => reject(new ApiError("NETWORK_ERROR"));
    xhr.onload = () => {
      let body: ChunkResult["body"] = {};
      try {
        body = JSON.parse(xhr.responseText) as ChunkResult["body"];
      } catch {
        // an empty or non-JSON error page from a proxy
      }
      resolve({ status: xhr.status, body });
    };
    xhr.send(chunk);
  });
}

function errorForStatus(result: ChunkResult): ApiError {
  switch (result.status) {
    case 401:
    case 403:
      return new ApiError("FORBIDDEN");
    case 404:
      return new ApiError("NOT_FOUND");
    case 413:
      return new ApiError("IMPORT_TOO_LARGE");
    case 501:
      return new ApiError("NOT_SUPPORTED");
    default:
      return new ApiError("UNKNOWN", result.body.error);
  }
}

/**
 * Uploads a bundle chunk by chunk. A chunk that fails on the network is sent again; when the server
 * says the chunk does not continue its file (409 with the size it has) the upload continues from
 * there, which is also how an upload that was interrupted can be resumed.
 */
export async function uploadBundle(
  id: string,
  file: Blob,
  onProgress: (uploaded: number) => void,
  chunkSize = CHUNK_SIZE,
): Promise<void> {
  let offset = 0;
  let failures = 0;

  // An empty file still needs one request so that the server learns it is empty.
  while (offset < file.size || offset === 0) {
    const chunk = file.slice(offset, offset + chunkSize);
    const base = offset;

    let result: ChunkResult;
    try {
      result = await sendChunk(id, base, chunk, (loaded) => onProgress(base + loaded));
    } catch (e) {
      if (++failures > MAX_RETRIES) throw e;
      continue;
    }

    if (result.status === 409 && typeof result.body.size === "number") {
      if (++failures > MAX_RETRIES) throw new ApiError("CONFLICT");
      offset = result.body.size;
      onProgress(offset);
      continue;
    }

    if (result.status >= 500 && result.status !== 501) {
      if (++failures > MAX_RETRIES) throw errorForStatus(result);
      continue;
    }

    if (result.status !== 200) throw errorForStatus(result);

    failures = 0;
    offset = result.body.size ?? base + chunk.size;
    onProgress(offset);

    if (file.size === 0) return;
  }
}

/** The address that downloads an incident as a bundle. */
export function incidentExportUrl(incidentId: string, withAttachments: boolean): string {
  return `/api/v2/incidents/${incidentId}/export?attachments=${withAttachments}`;
}

/**
 * Downloads an incident as a bundle and offers it to the user as a file.
 *
 * The export is fetched, not linked: the server only answers requests that carry the
 * X-Sitrep-Upload header, which a page on another site cannot add to a navigation (CSRF).
 */
export async function downloadIncidentExport(
  incidentId: string,
  withAttachments: boolean,
): Promise<void> {
  let response: Response;
  try {
    response = await fetch(incidentExportUrl(incidentId, withAttachments), {
      credentials: "same-origin",
      headers: { "X-Sitrep-Upload": "1" },
    });
  } catch {
    throw new ApiError("NETWORK_ERROR");
  }

  if (!response.ok) {
    let detail: string | undefined;
    try {
      detail = ((await response.json()) as { error?: string }).error;
    } catch {
      // an empty or non-JSON error page from a proxy
    }
    throw errorForStatus({ status: response.status, body: { error: detail } });
  }

  // The headers are in, but the body can still break off on the way (a dropped connection).
  let blob: Blob;
  try {
    blob = await response.blob();
  } catch {
    throw new ApiError("NETWORK_ERROR");
  }

  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `incident-${incidentId}.sitrep`;
  document.body.appendChild(link);
  link.click();
  link.remove();
  // The download has started once click() returns; release the blob afterwards.
  setTimeout(() => URL.revokeObjectURL(url), 0);
}
