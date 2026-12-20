import { useQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { AutoRefresh } from "@/components/auto-refresh";
import { CodeBlock } from "@/components/code-block";
import { ConfirmButton } from "@/components/confirm-button";
import { CopyButton } from "@/components/copy-button";
import { useCrumbs } from "@/components/crumbs";
import { DocumentStatusBadge, formatSize } from "@/components/documents/status";
import { Icon } from "@/components/icon";
import { Link } from "@/components/link";
import { TimeAgo } from "@/components/page";
import { Pending } from "@/components/pending";
import { Alert } from "@/components/ui/alert";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Facts } from "@/components/ui/facts";
import { NoValue } from "@/components/ui/text";
import { useAction } from "@/lib/api/action";
import { documentQueries } from "@/lib/api/queries-documents";
import type { Document } from "@/lib/api/types";
import { formatNumber } from "@/lib/text";
import {
  cancelDocument,
  deleteDocument,
  reprocessDocument
} from "../documents/changes";
import { Chunks } from "./chunks";
import { Elements } from "./elements";
import { ProgressCard } from "./progress-card";

const Actions = ({ name, document }: { name: string; document: Document }) => {
  const listHref = `/collections/${encodeURIComponent(name)}/documents`;
  const running =
    document.status === "pending" || document.status === "processing";
  const reprocess = useAction({
    run: () => reprocessDocument(name, document.id),
    done: () => ({ notice: "Queued for reprocessing." }),
    alert: true
  });
  const cancel = useAction({
    run: () => cancelDocument(name, document.id),
    done: () => ({ notice: "Ingestion canceled." }),
    alert: true
  });
  const remove = useAction({
    run: () => deleteDocument(name, document.id),
    done: () => ({ notice: `Deleted ${document.filename}.`, to: listHref }),
    alert: true
  });
  const busy = reprocess.isPending || cancel.isPending || remove.isPending;
  return (
    <div className="flex flex-wrap items-center gap-2">
      {running ? (
        <ConfirmButton
          disabled={busy}
          message="Cancel ingestion?"
          detail="The document is marked failed and any chunks stored so far are removed. You can reprocess it later."
          confirmLabel="Cancel ingestion"
          cancelLabel="Keep going"
          onConfirm={() => cancel.mutate()}
        >
          <Icon name="cancelled" />
          Cancel
        </ConfirmButton>
      ) : (
        <ConfirmButton
          disabled={busy}
          message={`Reprocess ${document.filename}?`}
          detail="Its chunks are dropped and rebuilt from the stored file with the collection's current settings."
          confirmLabel="Reprocess"
          onConfirm={() => reprocess.mutate()}
        >
          <Icon name="retry" />
          Reprocess
        </ConfirmButton>
      )}
      <ConfirmButton
        variant="danger"
        disabled={busy}
        message={`Delete ${document.filename}?`}
        detail="The file, its chunks and its vectors are removed. This can't be undone."
        confirmLabel="Delete"
        onConfirm={() => remove.mutate()}
      >
        <Icon name="trash" />
        Delete
      </ConfirmButton>
    </div>
  );
};

const Details = ({ document }: { document: Document }) => {
  return (
    <Card as="section" aria-labelledby="details-title">
      <CardHeader title="Details" id="details-title" />
      <CardBody>
        <Facts>
          <dt>ID</dt>
          <dd className="flex items-center gap-1 font-mono text-xs">
            {document.id}
            <CopyButton text={document.id} label="Copy" variant="plain" />
          </dd>
          <dt>Type</dt>
          <dd className="font-mono text-xs uppercase">{document.file_type}</dd>
          <dt>Size</dt>
          <dd>{formatSize(document.file_size)}</dd>
          <dt>Chunks</dt>
          <dd>{formatNumber(document.chunk_count)}</dd>
          <dt>Elements</dt>
          <dd>{formatNumber(document.multimodal_element_count)}</dd>
          <dt>Content hash</dt>
          <dd className="font-mono text-xs">
            {document.content_hash ?? <NoValue />}
          </dd>
          <dt>Added</dt>
          <dd>
            <TimeAgo time={document.created_at} />
          </dd>
          <dt>Updated</dt>
          <dd>
            <TimeAgo time={document.updated_at} />
          </dd>
        </Facts>
      </CardBody>
    </Card>
  );
};

export const DocumentView = () => {
  const { name = "", id = "" } = useParams({ strict: false });
  const read = useQuery(documentQueries.document(name, id));
  const base = `/collections/${encodeURIComponent(name)}`;
  useCrumbs([
    { label: "Collections", href: "/collections" },
    { label: name, href: base, switch: { kind: "collection", current: name } },
    { label: "Documents", href: `${base}/documents` },
    { label: read.data?.filename ?? "Document" }
  ]);
  if (!read.data) return <Pending queries={[read]} />;
  const document = read.data;
  const running =
    document.status === "pending" || document.status === "processing";
  const metadata = Object.keys(document.metadata).length > 0;

  return (
    <>
      <AutoRefresh topics={[`document:${document.id}`]} />
      <div className="flex flex-wrap items-start gap-x-4 gap-y-3">
        <div className="flex min-w-0 flex-1 basis-80 flex-col gap-1">
          <Link
            href={`/collections/${encodeURIComponent(name)}/documents`}
            className="inline-flex w-fit items-center gap-1 text-xs text-ink-muted hover:text-ink"
          >
            <Icon name="previous" size={14} />
            Documents
          </Link>
          <div className="flex flex-wrap items-center gap-2.5">
            <h2 className="text-base font-semibold wrap-anywhere">
              {document.filename}
            </h2>
            <DocumentStatusBadge
              status={document.status}
              progress={document.progress}
            />
          </div>
        </div>
        <Actions name={name} document={document} />
      </div>
      {document.status === "failed" && document.error_message && (
        <Alert tone="bad" title="Ingestion failed">
          <p className="wrap-anywhere">{document.error_message}</p>
        </Alert>
      )}
      {document.status === "ready" && document.error_message && (
        <Alert tone="warn" title="Ingested with a problem">
          <p className="wrap-anywhere">{document.error_message}</p>
        </Alert>
      )}
      <div className="grid gap-5 xl:grid-cols-2">
        <ProgressCard document={document} />
        <Details document={document} />
      </div>
      {metadata && (
        <CodeBlock
          label="Metadata"
          code={JSON.stringify(document.metadata, null, 2)}
        />
      )}
      <Chunks
        name={name}
        id={document.id}
        expected={document.chunk_count}
        processing={running}
      />
      {document.multimodal_element_count > 0 && (
        <Elements
          name={name}
          id={document.id}
          expected={document.multimodal_element_count}
        />
      )}
    </>
  );
};
