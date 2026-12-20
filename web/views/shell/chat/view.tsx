import { useQuery } from "@tanstack/react-query";
import { useEffect, useMemo } from "react";
import { AutoRefresh } from "@/components/auto-refresh";
import { useCrumbs } from "@/components/crumbs";
import { EmptyPage, PageHeader } from "@/components/page";
import { Pending } from "@/components/pending";
import { ButtonLink } from "@/components/ui/button";
import { chatQueries, collectionChoices } from "@/lib/api/queries-chat";
import type { Collection } from "@/lib/api/types";
import { Composer } from "./composer";
import { useConversations, useCurrent } from "./conversations";
import { History } from "./history";
import { type ChatSettings, settingsOf } from "./settings";
import { SettingsPopover } from "./settings-popover";
import { Starters } from "./starters";
import { Transcript } from "./transcript";
import { useChat } from "./use-chat";

export const ChatView = () => {
  useCrumbs([{ label: "Chat" }]);
  const collections = useQuery(collectionChoices());
  const preferences = useQuery(chatQueries.preferences());
  const settings = useMemo(
    () => settingsOf(preferences.data),
    [preferences.data]
  );
  const ready = collections.data && preferences.data;
  return (
    <div data-wide="" className="flex flex-col gap-5">
      <AutoRefresh topics={["collections"]} />
      <PageHeader
        title="Chat"
        meta={
          <span>
            Answers from one collection, citing the passages they came from.
            Chats are kept in this browser only.
          </span>
        }
      >
        {ready && <SettingsPopover settings={settings} />}
      </PageHeader>
      {ready ? (
        collections.data.collections.length === 0 ? (
          <EmptyPage
            title="No collections to chat with"
            icon="chat"
            action={
              <ButtonLink href="/collections" variant="primary" size="small">
                Go to collections
              </ButtonLink>
            }
          >
            Create a collection and add documents, then ask it questions here.
          </EmptyPage>
        ) : (
          <ChatFrame
            collections={collections.data.collections}
            settings={settings}
          />
        )
      ) : (
        <Pending queries={[collections, preferences]} />
      )}
    </div>
  );
};

const ChatFrame = ({
  collections,
  settings
}: {
  collections: Collection[];
  settings: ChatSettings;
}) => {
  const current = useCurrent();
  const draftCollection = useConversations((state) => state.draftCollection);
  const chooseCollection = useConversations((state) => state.chooseCollection);
  const streamingId = useConversations((state) => state.streamingId);
  const { send, resend, stop } = useChat(settings);

  const names = collections.map((c) => c.name);
  const collection = current?.collection ?? draftCollection;
  const known = names.includes(collection);

  useEffect(() => {
    if (!current && !names.includes(draftCollection) && names[0])
      chooseCollection(names[0]);
  }, [current, draftCollection, names, chooseCollection]);

  const busy = streamingId !== null;
  const note =
    current && !known ? (
      "This chat's collection no longer exists."
    ) : settings.model ? (
      <>
        Model <span className="font-mono">{settings.model}</span>
      </>
    ) : (
      "Instance default model"
    );

  return (
    <div className="flex flex-wrap items-start gap-5">
      <History busyId={streamingId} />
      <div className="flex min-w-0 flex-[999_1_480px] flex-col gap-3">
        <Transcript
          conversation={current}
          busy={busy}
          onResend={(fromIndex, text) => {
            if (current) resend(current.id, fromIndex, text);
          }}
          empty={
            <Starters
              collection={known ? collection : ""}
              model={settings.model}
              busy={busy}
              onAsk={(question) => send(question, collection)}
            />
          }
        />
        <Composer
          collections={collections}
          collection={known ? collection : ""}
          locked={current !== null && current.turns.length > 0}
          busy={busy}
          note={note}
          onCollection={chooseCollection}
          onSend={(text) => send(text, collection)}
          onStop={stop}
        />
      </div>
    </div>
  );
};
