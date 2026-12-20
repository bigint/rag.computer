import { useQuery } from "@tanstack/react-query";
import { useId, useRef, useState } from "react";
import { toast } from "sonner";
import { Meter } from "@/components/charts/meter";
import { ConfirmButton } from "@/components/confirm-button";
import { JsonField, parseJsonObject } from "@/components/documents/json-field";
import { formatSize } from "@/components/documents/status";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { Button } from "@/components/ui/button";
import { Card, CardFooter, CardHeader } from "@/components/ui/card";
import { StatusBadge } from "@/components/ui/status";
import { Truncate } from "@/components/ui/text";
import { useAction } from "@/lib/api/action";
import { documentQueries } from "@/lib/api/queries-documents";
import type { Collection } from "@/lib/api/types";
import type { Look } from "@/lib/states";
import { pluralize } from "@/lib/text";
import { cancelUploadSession } from "./changes";
import {
  splitAllowed,
  type UploadFile,
  type UploadState,
  useUpload
} from "./use-upload";

const SUPPORTED = [
  "pdf",
  "docx",
  "pptx",
  "xlsx",
  "md",
  "txt",
  "html",
  "htm",
  "csv",
  "png",
  "jpg",
  "jpeg",
  "tiff",
  "bmp",
  "gif"
];

const allowedTypes = (collection: Collection): string[] => {
  const raw = collection.metadata.allowed_file_types;
  if (!Array.isArray(raw)) return [];
  return raw
    .filter((v): v is string => typeof v === "string")
    .map((v) => v.toLowerCase().replace(/^\./, ""));
};

const stateLooks: Record<UploadState, Look> = {
  waiting: { tone: "mute", icon: "queued", label: "Waiting" },
  sending: { tone: "info", icon: "upload", label: "Sending" },
  sent: { tone: "ok", icon: "check", label: "Uploaded" },
  failed: { tone: "bad", icon: "bad", label: "Failed" }
};

export const UploadPanel = ({ collection }: { collection: Collection }) => {
  const name = collection.name;
  const allowed = allowedTypes(collection);
  const upload = useUpload(name);
  const [dragging, setDragging] = useState(false);
  const [metadata, setMetadata] = useState("");
  const files = useRef<HTMLInputElement>(null);
  const folder = useRef<HTMLInputElement>(null);
  const metadataId = useId();
  const parsed = parseJsonObject(metadata);

  const choose = (list: FileList | null) => {
    const chosen = Array.from(list ?? []);
    if (files.current) files.current.value = "";
    if (folder.current) folder.current.value = "";
    if (chosen.length === 0) return;
    if (!parsed.ok) {
      toast.error("Fix the metadata JSON before uploading.");
      return;
    }
    const { accepted, rejected } = splitAllowed(chosen, allowed);
    if (rejected.length > 0) {
      toast.error(
        `${pluralize(rejected.length, "file")} skipped: this collection doesn't allow that type.`
      );
    }
    void upload.start(accepted, parsed.value);
  };

  const accept = (allowed.length > 0 ? allowed : SUPPORTED)
    .map((t) => `.${t}`)
    .join(",");

  return (
    <Card as="section" aria-labelledby="upload-title">
      <CardHeader title="Upload" id="upload-title">
        <span className="text-xs font-normal text-ink-muted">
          {allowed.length > 0
            ? `Only ${allowed.map((t) => `.${t}`).join(", ")} files are allowed here.`
            : "PDF, Office, Markdown, HTML, text and images."}
        </span>
      </CardHeader>
      <div className="flex flex-col gap-3 p-4">
        {/* biome-ignore lint/a11y/noNoninteractiveElementInteractions: dropping is a shortcut; the buttons inside do the same by keyboard */}
        <section
          aria-label="Drop files to upload"
          className={
            dragging
              ? "flex flex-col items-center gap-3 rounded-card border border-dashed border-accent bg-surface px-6 py-6 text-center"
              : "flex flex-col items-center gap-3 rounded-card border border-dashed border-line-strong px-6 py-6 text-center"
          }
          onDragOver={(e) => {
            e.preventDefault();
            if (!dragging) setDragging(true);
          }}
          onDragLeave={(e) => {
            if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
              setDragging(false);
            }
          }}
          onDrop={(e) => {
            e.preventDefault();
            setDragging(false);
            choose(e.dataTransfer.files);
          }}
        >
          <span className="grid size-10 place-items-center rounded-lg border border-line text-ink-muted">
            <Icon name="upload" size={18} />
          </span>
          <p className="text-ink-muted">
            Drop files here to add them to{" "}
            <span className="font-mono text-ink">{name}</span>. Each file is
            parsed, chunked and embedded in the background.
          </p>
          <div className="flex flex-wrap justify-center gap-2">
            <Button
              type="button"
              variant="primary"
              disabled={upload.busy}
              onClick={() => files.current?.click()}
            >
              <Icon name="plus" />
              Choose files
            </Button>
            <Button
              type="button"
              disabled={upload.busy}
              onClick={() => folder.current?.click()}
            >
              Choose a folder
            </Button>
          </div>
          <input
            ref={files}
            type="file"
            multiple
            accept={accept}
            className="sr-only"
            tabIndex={-1}
            aria-hidden="true"
            onChange={(e) => choose(e.currentTarget.files)}
          />
          <input
            ref={folder}
            type="file"
            multiple
            className="sr-only"
            tabIndex={-1}
            aria-hidden="true"
            {...{ webkitdirectory: "" }}
            onChange={(e) => choose(e.currentTarget.files)}
          />
        </section>
        <details className="text-sm">
          <summary className="cursor-pointer text-xs font-medium text-ink-muted hover:text-ink">
            Metadata for the next upload
            {parsed.ok && parsed.value && (
              <span className="ms-1.5 font-normal">
                ({pluralize(Object.keys(parsed.value).length, "field")})
              </span>
            )}
          </summary>
          <div className="mt-2 max-w-160">
            <JsonField
              id={metadataId}
              label="Metadata JSON"
              hint="Every file in the next upload gets these fields. Search filters can match them."
              placeholder={'{\n  "source": "handbook",\n  "year": 2026\n}'}
              value={metadata}
              onChange={setMetadata}
            />
          </div>
        </details>
      </div>
      {upload.files.length > 0 && (
        <UploadProgress
          name={name}
          files={upload.files}
          sessionId={upload.sessionId}
          busy={upload.busy}
          onDismiss={upload.dismiss}
        />
      )}
    </Card>
  );
};

const UploadProgress = ({
  name,
  files,
  sessionId,
  busy,
  onDismiss
}: {
  name: string;
  files: UploadFile[];
  sessionId: string | null;
  busy: boolean;
  onDismiss: () => void;
}) => {
  const session = useQuery({
    ...documentQueries.uploadSession(name, sessionId ?? ""),
    enabled: sessionId !== null
  });
  const cancel = useAction({
    run: () => cancelUploadSession(name, sessionId ?? ""),
    done: () => ({ notice: "Upload canceled." }),
    alert: true
  });
  const sent = files.filter((f) => f.state === "sent").length;
  const failed = files.filter((f) => f.state === "failed").length;
  const s = session.data;
  const active = s ? s.active_files > 0 : false;

  return (
    <>
      <ul
        className="max-h-72 overflow-y-auto border-t border-line"
        aria-label="Files in this upload"
      >
        {files.map((file) => (
          <UploadRow key={file.key} name={name} file={file} />
        ))}
      </ul>
      <CardFooter
        action={
          <>
            {active && !busy && (
              <ConfirmButton
                variant="plain-danger"
                size="small"
                message="Cancel this upload?"
                detail="Files that haven't finished are removed from the collection. Finished documents stay."
                confirmLabel="Cancel upload"
                cancelLabel="Keep going"
                disabled={cancel.isPending}
                onConfirm={() => cancel.mutate()}
              >
                Cancel upload
              </ConfirmButton>
            )}
            <Button
              type="button"
              size="small"
              variant="plain"
              disabled={busy}
              onClick={onDismiss}
            >
              Dismiss
            </Button>
          </>
        }
      >
        <span role="status">
          {busy
            ? `Sending ${sent + failed} of ${files.length}.`
            : `${pluralize(sent, "file")} sent${failed > 0 ? `, ${failed} failed` : ""}.`}
          {s &&
            ` ${s.completed_files} ready, ${s.processing_files} processing, ${s.queued_files} queued${s.failed_files > 0 ? `, ${s.failed_files} failed` : ""}.`}
        </span>
      </CardFooter>
    </>
  );
};

const UploadRow = ({ name, file }: { name: string; file: UploadFile }) => {
  return (
    <li className="flex items-center gap-3 border-t border-line px-4 py-2 first:border-t-0">
      <Icon name="document" className="text-ink-subtle" />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex min-w-0 items-center gap-2">
          {file.documentId ? (
            <Link
              href={`/collections/${encodeURIComponent(name)}/documents/${file.documentId}`}
              className="min-w-0 truncate font-medium hover:underline"
            >
              {file.name}
            </Link>
          ) : (
            <Truncate text={file.name} className="font-medium" />
          )}
          <span className="shrink-0 text-xs text-ink-muted">
            {formatSize(file.size)}
          </span>
        </div>
        {file.state === "sending" && (
          <Meter value={file.fraction} max={1} className="w-full max-w-80" />
        )}
        {file.problem && <p className="text-xs text-bad">{file.problem}</p>}
      </div>
      <StatusBadge {...stateLooks[file.state]} />
    </li>
  );
};
