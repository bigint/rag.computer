import { post } from "@/lib/api/client";
import type { EvaluationRequest, EvaluationResponse } from "@/lib/api/types";

export const runEvaluation = (request: EvaluationRequest) =>
  post<EvaluationResponse>("/v1/evaluation", request);
