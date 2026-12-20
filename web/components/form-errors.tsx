import { Alert } from "@/components/ui/alert";
import { problemsOf } from "@/lib/api/action";
import { pluralize, toSentence } from "@/lib/text";

export const ErrorSummary = ({
  errors,
  labels
}: {
  errors?: Record<string, string[]>;
  labels: Record<string, string>;
}) => {
  const messages = Object.entries(errors ?? {}).flatMap(([name, list]) =>
    list.map((message) =>
      name === "base" ? message : `${labels[name] ?? name} ${message}`
    )
  );
  if (messages.length === 0) return null;
  return (
    <Alert
      tone="bad"
      title={`Please fix ${pluralize(messages.length, "problem")}`}
    >
      <ul>
        {messages.map((message) => (
          <li key={message}>{message}</li>
        ))}
      </ul>
    </Alert>
  );
};

export const FieldErrors = ({
  errors,
  name,
  id
}: {
  errors?: Record<string, string[]>;
  name: string;
  id?: string;
}) => {
  const messages = errors?.[name];
  if (!messages?.length) return null;
  return (
    <p id={id} role="alert" className="text-xs text-bad">
      {toSentence(messages)}
    </p>
  );
};

export const FormProblems = ({
  title,
  error,
  fields
}: {
  title?: string;
  error: unknown;
  fields: string[];
}) => {
  const state = problemsOf(error);
  const others = Object.entries(state.errors ?? {}).filter(
    ([name]) => !fields.includes(name)
  );
  if (!state.error && others.length === 0) return null;
  return (
    <Alert tone="bad" title={title}>
      {state.error && <p>{state.error}</p>}
      {others.map(([name, messages]) => (
        <p key={name}>
          {name === "base" ? "" : `${name} `}
          {toSentence(messages)}
        </p>
      ))}
    </Alert>
  );
};
