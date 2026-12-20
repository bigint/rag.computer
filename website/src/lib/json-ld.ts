export const jsonLd = (data: object) => ({
  type: "application/ld+json",
  children: JSON.stringify({
    "@context": "https://schema.org",
    ...data
  }).replace(/</g, "\\u003c")
});
