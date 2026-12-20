import { Icon } from "@/components/icon";
import { LoadError, ShellNotFound } from "@/components/route-states";
import { isStatus } from "@/lib/api/client";

type Read = {
  data: unknown;
  error: unknown;
  refetch: () => unknown;
};

export const Pending = ({ queries }: { queries: Read[] }) => {
  const failed = queries.find(
    (q) => q.data === undefined && q.error && !isStatus(q.error, 401)
  );
  if (failed && (isStatus(failed.error, 404) || isStatus(failed.error, 400))) {
    return <ShellNotFound />;
  }
  if (failed) {
    return (
      <LoadError
        why={failed.error instanceof Error ? failed.error.message : ""}
        onRetry={() => {
          for (const q of queries) if (q.error) void q.refetch();
        }}
      />
    );
  }
  return <Spinner />;
};

type Settling = {
  data: unknown;
  error: unknown;
  isPending: boolean;
  fetchStatus: string;
};

export const settled = (reads: Settling[]): boolean => {
  return reads.every(
    (q) =>
      q.data !== undefined ||
      q.error != null ||
      (q.isPending && q.fetchStatus === "idle")
  );
};

export const Spinner = () => {
  return (
    <div className="flex justify-center py-12 text-ink-faint" role="status">
      <Icon name="spinner" size={20} className="motion-safe:animate-spin" />
      <span className="sr-only">Loading…</span>
    </div>
  );
};
