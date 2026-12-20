import { ApiError, del, post } from "@/lib/api/client";
import type {
  Document,
  DocumentBatchDelete,
  DocumentBatchReprocess,
  JsonValue,
  Status,
  UploadSession,
  UploadSessionFile
} from "@/lib/api/types";
import { randomId } from "@/lib/uuid";

const collectionPath = (name: string): string =>
  `/v1/collections/${encodeURIComponent(name)}`;

const sessionPath = (name: string, id: string): string =>
  `${collectionPath(name)}/upload-sessions/${encodeURIComponent(id)}`;

export const deleteDocument = (name: string, id: string) =>
  del<Status>(`${collectionPath(name)}/documents/${encodeURIComponent(id)}`);

export const reprocessDocument = (name: string, id: string) =>
  post<Document>(
    `${collectionPath(name)}/documents/${encodeURIComponent(id)}/reprocess`
  );

export const deleteDocuments = (name: string, ids: string[]) =>
  post<DocumentBatchDelete>(`${collectionPath(name)}/documents/batch/delete`, {
    document_ids: ids
  });

export const reprocessDocuments = (name: string, ids: string[]) =>
  post<DocumentBatchReprocess>(
    `${collectionPath(name)}/documents/batch/reprocess`,
    { document_ids: ids }
  );

export const openUploadSession = (
  name: string,
  files: File[],
  metadata: { [key in string]: JsonValue } | undefined
) =>
  post<UploadSession>(`${collectionPath(name)}/upload-sessions`, {
    total_files: files.length,
    total_bytes: files.reduce((sum, file) => sum + file.size, 0),
    metadata
  });

export const completeUploadSession = (name: string, id: string) =>
  post<UploadSession>(`${sessionPath(name, id)}/complete`);

export const cancelUploadSession = (name: string, id: string) =>
  post<Status>(`${sessionPath(name, id)}/cancel`);

const bodyOf = (text: string): unknown => {
  if (text === "") return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
};

export const sendUploadFile = (
  name: string,
  sessionId: string,
  file: File,
  clientItemId: string,
  onProgress: (fraction: number) => void
): Promise<UploadSessionFile> => {
  const form = new FormData();
  form.append("client_item_id", clientItemId);
  form.append("file", file, file.name);
  return new Promise((resolve, reject) => {
    const request = new XMLHttpRequest();
    request.open("POST", `${sessionPath(name, sessionId)}/files`);
    request.setRequestHeader("Accept", "application/json");
    request.setRequestHeader("Idempotency-Key", randomId());
    request.upload.onprogress = (event) => {
      if (event.lengthComputable && event.total > 0) {
        onProgress(event.loaded / event.total);
      }
    };
    request.onload = () => {
      const body = bodyOf(request.responseText);
      if (request.status >= 200 && request.status < 300) {
        resolve(body as UploadSessionFile);
      } else {
        reject(new ApiError(request.status, body));
      }
    };
    request.onerror = () => {
      reject(new Error("The upload was interrupted."));
    };
    request.send(form);
  });
};

export const cancelDocument = (name: string, id: string) =>
  post<Document>(
    `${collectionPath(name)}/documents/${encodeURIComponent(id)}/cancel`
  );
