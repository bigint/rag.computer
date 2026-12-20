import { useId, useRef } from "react";
import { textareaClass } from "@/components/chat/textarea";
import { FormProblems } from "@/components/form-errors";
import { Icon } from "@/components/icon";
import { Badge } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Check, Field, Fields } from "@/components/ui/field";
import {
  clear,
  field,
  onSubmit,
  problemsOf,
  useAction
} from "@/lib/api/action";
import type { JsonValue } from "@/lib/api/types";
import { usePopover } from "@/lib/use-popover";
import { saveChatPreferences } from "./changes";
import type { ChatSettings } from "./settings";

const GUTTER = 8;
const GAP = 6;
const WIDTH = 400;

const suggestedModels = ["gpt-4.1", "gpt-4.1-mini", "gpt-4o", "gpt-4o-mini"];

const numberOrNull = (text: string): number | null => {
  if (text.trim() === "") return null;
  const value = Number(text);
  return Number.isFinite(value) ? value : null;
};

export const SettingsPopover = ({ settings }: { settings: ChatSettings }) => {
  const opener = useRef<HTMLButtonElement>(null);
  const panel = usePopover<HTMLDivElement>("menu", opener);

  const place = () => {
    const el = panel.ref.current;
    const at = opener.current?.getBoundingClientRect();
    if (!el || !at) return;
    const width = Math.min(WIDTH, window.innerWidth - GUTTER * 2);
    const left = Math.min(
      Math.max(at.right - width, GUTTER),
      window.innerWidth - GUTTER - width
    );
    el.style.setProperty("left", `${Math.round(left)}px`);
    el.style.setProperty("top", `${Math.round(at.bottom + GAP)}px`);
    el.style.setProperty("width", `${Math.round(width)}px`);
    el.style.setProperty(
      "max-height",
      `${Math.round(window.innerHeight - at.bottom - GAP - GUTTER)}px`
    );
  };

  return (
    <>
      <Button
        ref={opener}
        type="button"
        size="small"
        aria-expanded={panel.open}
        aria-controls="chat-settings"
        onClick={() => {
          place();
          panel.toggle();
        }}
      >
        <Icon name="settings" />
        Chat settings
      </Button>
      <div
        ref={panel.ref}
        id="chat-settings"
        popover="manual"
        className="fixed inset-auto m-0 origin-top-right overflow-y-auto rounded-lg border border-line bg-canvas shadow-lg"
      >
        {panel.open && (
          <>
            <AnswerForm settings={settings} onSaved={panel.close} />
            <KeyForm hasKey={settings.hasKey} />
          </>
        )}
      </div>
    </>
  );
};

const AnswerForm = ({
  settings,
  onSaved
}: {
  settings: ChatSettings;
  onSaved: () => void;
}) => {
  const listId = useId();
  const save = useAction({
    run: saveChatPreferences,
    done: () => ({ notice: "Chat settings saved." })
  });
  const state = problemsOf(save.error);
  return (
    <form
      className="flex flex-col gap-4 p-4"
      onSubmit={onSubmit((fields) => {
        const mode = field(fields, "search_mode");
        const chat: { [key: string]: JsonValue } = {
          model: field(fields, "model").trim() || null,
          temperature: numberOrNull(field(fields, "temperature")),
          top_k: numberOrNull(field(fields, "top_k")),
          search_mode: mode || null,
          rerank: fields.get("rerank") === "on",
          multimodal: fields.get("multimodal") === "on",
          system_prompt: field(fields, "system_prompt").trim() || null
        };
        save.mutate(chat, { onSuccess: onSaved });
      })}
    >
      <div className="flex flex-col gap-1">
        <h2 className="text-sm font-semibold">Answers</h2>
        <p className="text-xs text-ink-muted">
          Saved to your account. Blank fields use the instance and collection
          defaults.
        </p>
      </div>
      <FormProblems error={save.error} fields={[]} />
      <Fields>
        <Field
          label="Model"
          name="model"
          errors={state.errors}
          hint="Any model your chat provider serves."
        >
          <input
            id="model"
            name="model"
            type="text"
            list={listId}
            autoComplete="off"
            spellCheck={false}
            className="max-w-none font-mono"
            placeholder="Instance default"
            defaultValue={settings.model ?? ""}
          />
        </Field>
        <datalist id={listId}>
          {suggestedModels.map((model) => (
            <option key={model} value={model} />
          ))}
        </datalist>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Temperature" name="temperature" errors={state.errors}>
            <input
              id="temperature"
              name="temperature"
              type="number"
              min={0}
              max={2}
              step={0.1}
              className="font-mono"
              placeholder="Default"
              defaultValue={settings.temperature ?? ""}
            />
          </Field>
          <Field label="Sources (top K)" name="top_k" errors={state.errors}>
            <input
              id="top_k"
              name="top_k"
              type="number"
              min={1}
              max={100}
              className="font-mono"
              placeholder="Default"
              defaultValue={settings.topK ?? ""}
            />
          </Field>
        </div>
        <Field label="Search mode" name="search_mode" errors={state.errors}>
          <select
            id="search_mode"
            name="search_mode"
            className="max-w-none"
            defaultValue={settings.searchMode ?? ""}
          >
            <option value="">Collection default</option>
            <option value="semantic">Semantic</option>
            <option value="keyword">Keyword</option>
            <option value="hybrid">Hybrid</option>
          </select>
        </Field>
        <div className="flex flex-col gap-2">
          <Check>
            <input
              type="checkbox"
              name="rerank"
              defaultChecked={settings.rerank ?? false}
            />
            <span>
              Rerank sources
              <span className="block text-xs text-ink-muted">
                Uses the collection's reranker when it has one.
              </span>
            </span>
          </Check>
          <Check>
            <input
              type="checkbox"
              name="multimodal"
              defaultChecked={settings.multimodal ?? false}
            />
            <span>
              Include images
              <span className="block text-xs text-ink-muted">
                Sends retrieved images when the collection keeps them.
              </span>
            </span>
          </Check>
        </div>
        <Field
          label="System prompt"
          name="system_prompt"
          errors={state.errors}
          hint="Leave blank for bigRAG's grounded prompt, which asks for cited answers."
        >
          <textarea
            id="system_prompt"
            name="system_prompt"
            rows={4}
            className={textareaClass}
            defaultValue={settings.systemPrompt ?? ""}
          />
        </Field>
      </Fields>
      <div className="flex justify-end">
        <Button
          type="submit"
          variant="primary"
          size="small"
          disabled={save.isPending}
        >
          Save settings
        </Button>
      </div>
    </form>
  );
};

const KeyForm = ({ hasKey }: { hasKey: boolean }) => {
  const save = useAction({
    run: (key: string | null) => saveChatPreferences({ openai_key: key }),
    done: (_, key) => ({
      notice: key ? "Chat key saved." : "Chat key removed."
    })
  });
  const state = problemsOf(save.error);
  const keyErrors = state.errors?.["chat.openai_key"];
  const errors = keyErrors
    ? {
        openai_key: keyErrors.map((message) =>
          /^[a-z]/.test(message) ? `The key ${message}` : message
        )
      }
    : undefined;
  return (
    <form
      className="flex flex-col gap-3 border-t border-line p-4"
      onSubmit={onSubmit((fields, form) => {
        const key = field(fields, "openai_key").trim();
        if (key === "") return;
        save.mutate(key, { onSuccess: () => clear(form, "openai_key") });
      })}
    >
      <div className="flex items-center gap-2">
        <h2 className="text-sm font-semibold">Your chat key</h2>
        {hasKey ? <Badge tone="ok">Saved</Badge> : <Badge>Not set</Badge>}
      </div>
      <p className="text-xs text-ink-muted">
        Used for your chats instead of the instance key, checked with the chat
        provider before it's saved, and never shown again.
      </p>
      {!errors && <FormProblems error={save.error} fields={[]} />}
      <Field label="API key" name="openai_key" errors={errors}>
        <input
          id="openai_key"
          name="openai_key"
          type="password"
          autoComplete="off"
          className="max-w-none font-mono"
          placeholder={hasKey ? "Paste a new key to replace it" : "sk-…"}
        />
      </Field>
      <div className="flex justify-end gap-2">
        {hasKey && (
          <Button
            type="button"
            variant="plain-danger"
            size="small"
            disabled={save.isPending}
            onClick={() => save.mutate(null)}
          >
            Remove key
          </Button>
        )}
        <Button type="submit" size="small" disabled={save.isPending}>
          Save key
        </Button>
      </div>
    </form>
  );
};
