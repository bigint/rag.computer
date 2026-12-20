import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { logQueries } from "@/lib/api/queries-logs";
import { ACCESS_ACTIONS, METHODS, STATUS_FAMILIES } from "./access-words";
import { FilterSelect } from "./filter-select";

export const ACCESS_KEYS = [
  "method",
  "status",
  "outcome",
  "action",
  "actor",
  "path",
  "collection"
] as const;

type Key = (typeof ACCESS_KEYS)[number];

const TextFilter = ({
  name,
  label,
  placeholder,
  value,
  onChange
}: {
  name: Key;
  label: string;
  placeholder: string;
  value: string;
  onChange: (key: Key, value: string) => void;
}) => {
  const id = `access-${name}`;
  return (
    <>
      <label htmlFor={id} className="sr-only">
        {label}
      </label>
      <input
        key={value}
        id={id}
        name={name}
        type="search"
        autoComplete="off"
        className="w-44 font-mono"
        placeholder={placeholder}
        defaultValue={value}
        onBlur={(event) => {
          if (event.target.value.trim() !== value) {
            onChange(name, event.target.value.trim());
          }
        }}
      />
    </>
  );
};

export const AccessFilters = ({
  filter,
  onChange,
  onClear
}: {
  filter: Record<Key, string>;
  onChange: (key: Key, value: string) => void;
  onClear?: () => void;
}) => {
  const actors = useQuery(logQueries.actors());
  return (
    <form
      data-dense=""
      aria-label="Filter requests"
      className="flex flex-wrap items-center gap-2 border-b border-line px-4 py-2.5"
      onSubmit={(event) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        for (const key of ["path", "collection"] as const) {
          const value = form.get(key);
          if (typeof value === "string" && value.trim() !== filter[key]) {
            onChange(key, value.trim());
          }
        }
      }}
    >
      <FilterSelect
        id="access-method"
        label="Method"
        value={filter.method}
        className="w-auto"
        onChange={(value) => onChange("method", value)}
      >
        <option value="">Any method</option>
        {METHODS.map((method) => (
          <option key={method} value={method}>
            {method}
          </option>
        ))}
      </FilterSelect>
      <FilterSelect
        id="access-status"
        label="Status"
        value={filter.status}
        className="w-auto"
        onChange={(value) => onChange("status", value)}
      >
        <option value="">Any status</option>
        {STATUS_FAMILIES.map((family) => (
          <option key={family} value={family}>
            {family}
          </option>
        ))}
      </FilterSelect>
      <FilterSelect
        id="access-outcome"
        label="Outcome"
        value={filter.outcome}
        className="w-auto"
        onChange={(value) => onChange("outcome", value)}
      >
        <option value="">Any outcome</option>
        <option value="ok">Succeeded</option>
        <option value="failed">Failed</option>
      </FilterSelect>
      <FilterSelect
        id="access-action"
        label="Action"
        value={filter.action}
        className="w-auto"
        onChange={(value) => onChange("action", value)}
      >
        <option value="">Any action</option>
        {ACCESS_ACTIONS.map((action) => (
          <option key={action} value={action}>
            {action}
          </option>
        ))}
      </FilterSelect>
      <FilterSelect
        id="access-actor"
        label="User"
        value={filter.actor}
        className="w-auto"
        onChange={(value) => onChange("actor", value)}
      >
        <option value="">Any user</option>
        {actors.data?.users.map((user) => (
          <option key={user.id} value={user.id}>
            {user.display_name}
          </option>
        ))}
      </FilterSelect>
      <TextFilter
        name="path"
        label="Path contains"
        placeholder="/v1/collections"
        value={filter.path}
        onChange={onChange}
      />
      <TextFilter
        name="collection"
        label="Collection"
        placeholder="Collection"
        value={filter.collection}
        onChange={onChange}
      />
      <button type="submit" className="sr-only">
        Apply filters
      </button>
      {onClear && (
        <Button type="button" variant="plain" size="small" onClick={onClear}>
          Clear filters
        </Button>
      )}
    </form>
  );
};
