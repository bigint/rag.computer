import {
  type QueryClient,
  useMutation,
  useQueryClient
} from "@tanstack/react-query";
import { toast } from "sonner";
import { useRouter } from "@/lib/navigation";
import { truncate } from "@/lib/text";
import { ApiError, isStatus } from "./client";

const tryAgain = "Something went wrong. Try again.";

export type Problems = {
  error?: string;
  errors?: Record<string, string[]>;
};

export const problemsOf = (error: unknown): Problems => {
  if (!error) return {};
  if (error instanceof ApiError) {
    const fields = error.fields;
    if (fields) return { errors: fields };
    return { error: error.said ?? tryAgain };
  }
  return { error: tryAgain };
};

export const field = (form: FormData, name: string): string => {
  const value = form.get(name);
  return typeof value === "string" ? value : "";
};

export const onSubmit = (
  run: (fields: FormData, form: HTMLFormElement) => void
) => {
  return (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    run(new FormData(event.currentTarget), event.currentTarget);
  };
};

export const clear = (form: HTMLFormElement, ...names: string[]): void => {
  for (const name of names) {
    const input = form.elements.namedItem(name);
    if (input instanceof HTMLInputElement) input.value = "";
  }
};

const reads = {
  predicate: (query: { meta?: { stream?: boolean } }) => !query.meta?.stream
};

const leave = (client: QueryClient): void => {
  void client.invalidateQueries({ ...reads, refetchType: "none" });
  client.removeQueries({ ...reads, type: "inactive" });
};

type Outcome = { notice?: string; to?: string } | undefined;

const toastLength = 500;

export const useAction = <TData = void, TVariables = void>(options: {
  run: (variables: TVariables) => Promise<TData>;
  done?: (data: TData, variables: TVariables) => Outcome;
  alert?: boolean;
}) => {
  const router = useRouter();
  const client = useQueryClient();
  return useMutation({
    mutationFn: options.run,
    gcTime: 0,
    onSuccess: async (data, variables) => {
      const { notice, to } = options.done?.(data, variables) ?? {};
      if (notice) toast.success(truncate(notice, toastLength));
      const here = window.location.pathname + window.location.search;
      if (to && to !== here) {
        leave(client);
        router.push(to);
        return;
      }
      await client.invalidateQueries(reads);
    },
    onError: (error) => {
      if (!options.alert) return;
      if (isStatus(error, 401)) return;
      const { error: sentence, errors } = problemsOf(error);
      const why = sentence ?? Object.values(errors ?? {}).flat()[0];
      if (why) toast.error(truncate(why, toastLength));
    }
  });
};
