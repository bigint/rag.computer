import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Navigate } from "@tanstack/react-router";
import { useState } from "react";
import { AuthPage, Steps } from "@/components/auth/auth-page";
import { Pending } from "@/components/pending";
import { queries } from "@/lib/api/queries";
import { AccountStep } from "./setup-account";
import { DoneStep } from "./setup-done";
import { EmbeddingStep } from "./setup-embedding";

const STEPS = ["Account", "Embedding", "Done"] as const;

const INTROS = [
  "This first account is an admin. It can create collections, mint API keys and change every setting, so keep its password somewhere safe.",
  "Collections embed their documents with a model you choose. Save one now as the default, or add it later under Models.",
  "Your instance is ready. Create a collection and upload documents to start searching."
];

const TITLES = ["Welcome to bigRAG", "Pick an embedding model", "All set"];

export const Setup = () => {
  const status = useQuery(queries.setupStatus());
  const client = useQueryClient();
  const [step, setStep] = useState(0);
  const signedUp = () => {
    setStep(1);
    client.setQueryData(queries.setupStatus().queryKey, (was) =>
      was ? { ...was, needs_setup: false } : was
    );
  };
  if (step === 0 && status.data && !status.data.needs_setup) {
    return <Navigate to="/" replace />;
  }
  if (!status.data) return <Pending queries={[status]} />;
  return (
    <AuthPage
      wide
      version={status.data.version}
      title={TITLES[step] ?? ""}
      intro={INTROS[step]}
    >
      <Steps steps={STEPS} current={step} />
      {step === 0 && <AccountStep onDone={signedUp} />}
      {step === 1 && <EmbeddingStep onDone={() => setStep(2)} />}
      {step === 2 && <DoneStep />}
    </AuthPage>
  );
};
