import { expect, test } from "@playwright/test";
import { formatSynopsis } from "../src/lib/catalog";

test("synopses preserve paragraphs and decode each text fragment independently", () => {
  expect(
    formatSynopsis(
      '<p title="A > B">First&nbsp;<b>line</b><br/>2 < 3 and 4 > 1</p>' +
        "<div>Use &lt;br&gt; &amp; &#x2014; &#39;quotes&#39;</div>" +
        "&am<i></i>p;\r\nLast line",
    ),
  ).toEqual([
    "First line",
    "2 < 3 and 4 > 1",
    "Use <br> & — 'quotes'",
    "&amp;",
    "Last line",
  ]);
});

test("synopses distinguish quoted attributes and comments from comparisons", () => {
  expect(
    formatSynopsis(
      '<p title="2 < 3">First</p>' +
        "<!-- author's note -->Text<br title='3 > 2 and 2 < 3'>" +
        "a < b and c > d",
    ),
  ).toEqual(["First", "Text", "a < b and c > d"]);
});
