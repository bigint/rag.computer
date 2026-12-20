import type {
  ChunkStrategy,
  EmbeddingProvider,
  SearchMode
} from "@/lib/api/types";

export const PROVIDERS: [EmbeddingProvider, string][] = [
  ["openai", "OpenAI"],
  ["openai_compatible", "OpenAI-compatible"],
  ["cohere", "Cohere"],
  ["voyage", "Voyage"]
];

export const providerName = (provider: EmbeddingProvider): string =>
  PROVIDERS.find(([id]) => id === provider)?.[1] ?? provider;

export const SEARCH_MODES: [SearchMode, string][] = [
  ["semantic", "Semantic"],
  ["keyword", "Keyword"],
  ["hybrid", "Hybrid"]
];

export const searchModeName = (mode: SearchMode): string =>
  SEARCH_MODES.find(([id]) => id === mode)?.[1] ?? mode;

export const CHUNK_STRATEGIES: [ChunkStrategy, string, string][] = [
  [
    "paragraph",
    "Paragraph",
    "Splits on blank lines, then joins short paragraphs."
  ],
  [
    "recursive",
    "Recursive",
    "Splits on headings, paragraphs, lines and words in turn."
  ]
];

export const strategyName = (strategy: ChunkStrategy): string =>
  CHUNK_STRATEGIES.find(([id]) => id === strategy)?.[1] ?? strategy;

export const textareaClass =
  "block w-full max-w-160 resize-y rounded-md border border-field-line bg-canvas px-2.5 py-1.5 text-sm text-ink placeholder:text-ink-faint focus:border-accent focus:ring-4 focus:ring-accent-soft focus:outline-1 focus:outline-accent aria-invalid:border-bad-line";
