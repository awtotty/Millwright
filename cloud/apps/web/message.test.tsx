import { it, expect } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { MessageText } from "./message";
it("renders markdown and scoped evidence citations", () => {
  const html = renderToStaticMarkup(
    <MessageText text={"**Updated** [worker:script]"} onEvidence={() => {}} />,
  );
  expect(html).toContain("<strong>Updated</strong>");
  expect(html).toContain('class="citation"');
});
it("does not render raw HTML, scripts, remote images, or unsafe links", () => {
  const html = renderToStaticMarkup(
    <MessageText
      text={
        "<script>alert(1)</script>\n\n![tracking](https://evil.test/pixel)\n\n[bad](javascript:alert)"
      }
      onEvidence={() => {}}
    />,
  );
  expect(html).not.toContain("<script");
  expect(html).not.toContain("<img");
  expect(html).not.toContain('href="javascript:');
});
