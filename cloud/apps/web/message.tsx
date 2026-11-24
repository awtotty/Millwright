import Markdown from "react-markdown";
export function MessageText({
  text,
  onEvidence,
}: {
  text: string;
  onEvidence: (id: string) => void;
}) {
  const content = text.replace(
    /\[([a-z0-9-]+:(?:script|skill:[a-z0-9-]+))\](?!\()/g,
    (_all, id) => `[${id}](#evidence=${id})`,
  );
  return (
    <Markdown
      skipHtml
      components={{
        a: ({ href, children }) =>
          href?.startsWith("#evidence=") ? (
            <button
              className="citation"
              onClick={() => onEvidence(href.slice(10))}
            >
              {children}
            </button>
          ) : href && /^https?:\/\//.test(href) ? (
            <a href={href} target="_blank" rel="noopener noreferrer">
              {children}
            </a>
          ) : (
            <span>{children}</span>
          ),
        img: () => <span className="stamp">[External image omitted]</span>,
      }}
    >
      {content}
    </Markdown>
  );
}
