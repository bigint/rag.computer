type OgCardProps = { title: string; description: string; section?: string };

const Mark = () => (
  <svg width="36" height="36" viewBox="0 0 32 32" aria-hidden="true">
    <g fill="none" stroke="#18181b" strokeWidth="2.5">
      <circle cx="16" cy="16" r="13" />
      <ellipse cx="16" cy="16" rx="5.5" ry="13" />
    </g>
  </svg>
);

const stack = ["Docling", "Postgres + pgvector", "One Go binary"];

export const OgCard = ({ title, description, section }: OgCardProps) => (
  <div
    style={{
      display: "flex",
      flexDirection: "column",
      width: "100%",
      height: "100%",
      padding: "64px 72px",
      backgroundColor: "#ffffff",
      color: "#18181b"
    }}
  >
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between"
      }}
    >
      <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
        <Mark />
        <span style={{ fontSize: 30, fontWeight: 600 }}>bigRAG</span>
      </div>
      <span style={{ fontSize: 24, color: "#71717a" }}>
        {section ? `Docs · ${section}` : "Docs"}
      </span>
    </div>
    <div
      style={{
        marginTop: 64,
        fontSize: 76,
        fontWeight: 700,
        letterSpacing: "-0.04em",
        lineHeight: 1.05
      }}
    >
      {title}
    </div>
    <div
      style={{
        marginTop: 22,
        maxWidth: 1000,
        fontSize: 30,
        lineHeight: 1.35,
        color: "#52525b",
        lineClamp: 2
      }}
    >
      {description}
    </div>
    <div
      style={{
        display: "flex",
        gap: 12,
        marginTop: "auto",
        paddingTop: 28,
        borderTop: "1px solid #e4e4e7"
      }}
    >
      {stack.map((item) => (
        <span
          key={item}
          style={{
            padding: "8px 16px",
            border: "1px solid #e4e4e7",
            borderRadius: 8,
            fontSize: 22,
            color: "#52525b"
          }}
        >
          {item}
        </span>
      ))}
    </div>
  </div>
);
