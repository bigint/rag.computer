import { type ErrorComponentProps, useRouter } from "@tanstack/react-router";
import { EmptyState, PageHeader, PageTitle } from "@/components/page";
import { Button, ButtonLink } from "@/components/ui/button";
import { titleOf, useDocumentTitle } from "@/lib/use-document-title";

const useRetry = (reset: () => void) => {
  const router = useRouter();
  return () => {
    reset();
    void router.invalidate();
  };
};

const Alone = ({ children }: { children: React.ReactNode }) => {
  return (
    <div className="grid min-h-svh place-items-center bg-surface px-4">
      <main className="flex w-full max-w-sm flex-col gap-6 py-12">
        <div className="flex flex-col gap-5 rounded-card border border-line bg-canvas p-6">
          {children}
        </div>
      </main>
    </div>
  );
};

export const ErrorPage = ({ reset }: ErrorComponentProps) => {
  useDocumentTitle(titleOf("Something went wrong"));
  const retry = useRetry(reset);
  return (
    <Alone>
      <PageTitle>Something went wrong</PageTitle>
      <p>bigRAG couldn&apos;t load this page.</p>
      <Button type="button" variant="primary" block onClick={retry}>
        Try again
      </Button>
    </Alone>
  );
};

export const LoadError = ({
  why,
  onRetry
}: {
  why: string;
  onRetry: () => void;
}) => {
  return (
    <div
      className="flex flex-col items-center gap-3 rounded-card border border-dashed border-line px-6 py-10 text-center"
      role="alert"
    >
      <div className="flex flex-col gap-1">
        <p className="font-medium">bigRAG couldn&apos;t load this page.</p>
        {why && <p className="text-sm text-ink-muted">{why}</p>}
      </div>
      <Button type="button" onClick={onRetry}>
        Try again
      </Button>
    </div>
  );
};

export const ShellError = ({ error, reset }: ErrorComponentProps) => {
  useDocumentTitle(titleOf("Something went wrong"));
  const retry = useRetry(reset);
  return (
    <>
      <PageHeader title="Something went wrong" />
      <LoadError
        why={error instanceof Error ? error.message : ""}
        onRetry={retry}
      />
    </>
  );
};

export const ShellNotFound = () => {
  useDocumentTitle(titleOf("Not found"));
  return (
    <EmptyState
      icon="search"
      title="This page doesn't exist."
      action={<ButtonLink href="/">Back to Overview</ButtonLink>}
    >
      It may have been deleted, or the address has a typo.
    </EmptyState>
  );
};
