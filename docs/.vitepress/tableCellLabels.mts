import type MarkdownIt from "markdown-it";

// A table that stacks on a phone shows each cell under its column's name,
// so every body cell carries the text of its header as data-label.

const markupInHeader = /[`*_]/g;

export function tableCellLabels(md: MarkdownIt) {
  md.core.ruler.push("table_cell_labels", (state) => {
    let headers: string[] = [];
    let insideHead = false;
    let column = 0;
    for (let index = 0; index < state.tokens.length; index++) {
      const token = state.tokens[index];
      if (token.type === "table_open") headers = [];
      else if (token.type === "thead_open") insideHead = true;
      else if (token.type === "thead_close") insideHead = false;
      else if (token.type === "tr_open") column = 0;
      else if (token.type === "th_open" && insideHead) {
        headers.push((state.tokens[index + 1]?.content ?? "").replace(markupInHeader, ""));
      } else if (token.type === "td_open") {
        const label = headers[column];
        if (label) token.attrSet("data-label", label);
        column++;
      }
    }
  });
}
