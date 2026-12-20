import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useRef, useState } from "react";
import { toast } from "sonner";
import { problemsOf } from "@/lib/api/action";
import type { JsonValue } from "@/lib/api/types";
import { pluralize } from "@/lib/text";
import {
  completeUploadSession,
  openUploadSession,
  sendUploadFile
} from "./changes";

export type UploadState = "waiting" | "sending" | "sent" | "failed";

export type UploadFile = {
  key: string;
  name: string;
  size: number;
  fraction: number;
  state: UploadState;
  problem?: string;
  documentId?: string;
};

const CONCURRENCY = 4;

const nameOf = (file: File): string => file.webkitRelativePath || file.name;

const extensionOf = (name: string): string => {
  const dot = name.lastIndexOf(".");
  return dot < 0 ? "" : name.slice(dot + 1).toLowerCase();
};

export const splitAllowed = (files: File[], allowed: string[]) => {
  if (allowed.length === 0) return { accepted: files, rejected: [] as File[] };
  const accepted: File[] = [];
  const rejected: File[] = [];
  for (const file of files) {
    (allowed.includes(extensionOf(file.name)) ? accepted : rejected).push(file);
  }
  return { accepted, rejected };
};

const reasonOf = (error: unknown): string => {
  const { error: sentence, errors } = problemsOf(error);
  return sentence ?? Object.values(errors ?? {}).flat()[0] ?? "Upload failed.";
};

export const useUpload = (name: string) => {
  const client = useQueryClient();
  const [files, setFiles] = useState<UploadFile[]>([]);
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const running = useRef(false);

  const patch = useCallback((key: string, change: Partial<UploadFile>) => {
    setFiles((list) =>
      list.map((file) => (file.key === key ? { ...file, ...change } : file))
    );
  }, []);

  const start = useCallback(
    async (
      chosen: File[],
      metadata: { [key in string]: JsonValue } | undefined
    ) => {
      if (running.current || chosen.length === 0) return;
      running.current = true;
      setBusy(true);
      const stamp = Date.now();
      const entries = chosen.map((file, index) => ({
        file,
        key: `${stamp}:${index}:${nameOf(file)}:${file.size}:${file.lastModified}`
      }));
      setFiles(
        entries.map(({ file, key }) => ({
          key,
          name: nameOf(file),
          size: file.size,
          fraction: 0,
          state: "waiting"
        }))
      );
      try {
        const session = await openUploadSession(name, chosen, metadata);
        setSessionId(session.id);
        let next = 0;
        let failed = 0;
        const worker = async () => {
          while (next < entries.length) {
            const entry = entries[next++];
            if (!entry) return;
            patch(entry.key, { state: "sending" });
            try {
              const answer = await sendUploadFile(
                name,
                session.id,
                entry.file,
                entry.key,
                (fraction) => patch(entry.key, { fraction })
              );
              const problem =
                answer.item.status === "failed"
                  ? (answer.item.error_message ?? "Upload failed.")
                  : undefined;
              if (problem) failed++;
              patch(entry.key, {
                state: problem ? "failed" : "sent",
                fraction: 1,
                problem,
                documentId: answer.item.document_id ?? undefined
              });
            } catch (error) {
              failed++;
              patch(entry.key, { state: "failed", problem: reasonOf(error) });
            }
          }
        };
        await Promise.all(
          Array.from({ length: Math.min(CONCURRENCY, entries.length) }, worker)
        );
        if (failed < entries.length) {
          await completeUploadSession(name, session.id);
        }
        if (failed === 0) {
          toast.success(`Queued ${pluralize(entries.length, "file")}.`);
        } else {
          toast.error(
            `${pluralize(failed, "file")} of ${entries.length} didn't upload.`
          );
        }
      } catch (error) {
        toast.error(reasonOf(error));
        setFiles((list) =>
          list.map((file) =>
            file.state === "waiting"
              ? { ...file, state: "failed", problem: "Not sent." }
              : file
          )
        );
      } finally {
        running.current = false;
        setBusy(false);
        await client.invalidateQueries({ queryKey: ["collections", name] });
      }
    },
    [client, name, patch]
  );

  const dismiss = useCallback(() => {
    if (running.current) return;
    setFiles([]);
    setSessionId(null);
  }, []);

  return { files, sessionId, busy, start, dismiss };
};
