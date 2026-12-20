import { useRouter, useSearchParams } from "@/lib/navigation";

export const FilterSelect = ({
  id,
  label,
  value,
  onChange,
  className = "w-40",
  children
}: {
  className?: string;
  id: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  children: React.ReactNode;
}) => {
  return (
    <>
      <label htmlFor={id} className="sr-only">
        {label}
      </label>
      <select
        id={id}
        className={className}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      >
        {children}
      </select>
    </>
  );
};

export const useParams = <K extends string>(
  keys: readonly K[]
): [Record<K, string>, (key: K, value: string) => void, () => void] => {
  const search = useSearchParams();
  const router = useRouter();
  const values = {} as Record<K, string>;
  for (const key of keys) values[key] = search.get(key) ?? "";
  const go = (edit: (params: URLSearchParams) => void) => {
    const params = new URLSearchParams(window.location.search);
    edit(params);
    const query = params.toString();
    router.replace(`${window.location.pathname}${query ? `?${query}` : ""}`);
  };
  const set = (key: K, value: string) =>
    go((params) => {
      if (value) params.set(key, value);
      else params.delete(key);
    });
  const clear = () =>
    go((params) => {
      for (const key of keys) params.delete(key);
    });
  return [values, set, clear];
};
