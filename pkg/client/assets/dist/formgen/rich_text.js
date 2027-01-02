import { createLogger as q } from "../shared/logger.js";
var M = q("RichText"), N = 'textarea[data-fg-component="wysiwyg"]:not([data-wysiwyg-initialized])', k = ".wysiwyg-editor", O = "py-3 px-4 block w-full border border-gray-200 rounded-lg font-mono text-sm focus:border-blue-500 focus:ring-blue-500 disabled:opacity-50 disabled:pointer-events-none dark:bg-slate-900 dark:text-gray-400 dark:border-gray-700", C = "Shown as HTML. The editor would lose parts of this text, such as line breaks, pictures or tables.", x = {
  a: "a",
  b: "strong",
  strong: "strong",
  i: "em",
  em: "em",
  s: "s",
  strike: "s",
  del: "s",
  u: "u",
  code: "code"
}, I = {
  li: "p",
  blockquote: "p",
  pre: "code"
};
function A(e) {
  const o = document.createElement("template");
  return o.innerHTML = e, o;
}
function T(e) {
  const { content: o } = A(e);
  let t = "", f = "", d = "", u = !1;
  const m = (n = "") => {
    t += `
${n}
`, f = "", d = "", u = !1;
  }, b = (n, s) => {
    const l = Array.from(new Set(s)).sort().join(" ");
    u && (t += d), l !== f && (t += `{${l}}`), t += n, f = l, d = "", u = !0;
  }, r = (n, s, l) => {
    n.childNodes.forEach((a) => {
      if (a instanceof Text) {
        if (l) {
          b(a.data.replace(/\n/g, "\\n"), s);
          return;
        }
        (a.data.match(/[ \t\r\n\f]+|[^ \t\r\n\f]+/g) ?? []).forEach((p) => {
          /^[ \t\r\n\f]/.test(p) ? d || (d = n === o && p.includes(`
`) ? "\\n" : " ") : b(p, s);
        });
        return;
      }
      if (!(a instanceof Element)) {
        m(`<!--${a.nodeValue ?? ""}-->`);
        return;
      }
      const i = a.localName, c = Array.from(a.attributes, (p) => ` ${p.name}="${p.value}"`).sort().join(""), y = !a.childElementCount && !a.textContent?.trim();
      if (i === "br") {
        b(`<br${c}>`, s), u = !1;
        return;
      }
      if (x[i] && !l) {
        y && c && b(`<${i}${c}>`, s), r(a, [...s, x[i] + c], !1);
        return;
      }
      const h = !c && (i === "p" || i === "code" && l);
      m(h ? "" : `<${i}${c}>`), i === "p" && y && (t += "<p>"), r(a, s, l || i === "pre"), m(h ? "" : `</${i}>`);
    });
  };
  return r(o, [], !1), t.replace(/\n+/g, `
`).trim();
}
var w = [
  "class",
  "target",
  "rel"
], L = "stored-link-", S = /* @__PURE__ */ new Map(), R = Math.random().toString(36).slice(2);
function H(e) {
  const o = A(e), { content: t } = o, f = Object.entries(I).filter(([r, n]) => t.querySelector(r) && !t.querySelector(`${r} > ${n}`)), d = e.trim() !== "" && Array.from(t.children).every((r) => x[r.localName] || r.localName === "br");
  t.querySelectorAll("a").forEach((r) => {
    const n = `${L}${R}-${S.size}`;
    S.set(n, w.map((s) => r.getAttribute(s))), r.className = n;
  });
  const u = document.createTreeWalker(t, NodeFilter.SHOW_TEXT);
  for (; u.nextNode(); ) {
    const r = u.currentNode;
    r.parentElement?.closest("pre") || (r.data = r.data.replace(/[ \t\r\n\f]+/g, " "));
  }
  const m = (r) => r.replaceWith(...Array.from(r.childNodes)), b = (r) => {
    const n = A(r);
    n.content.querySelectorAll(`a[class*="${L}"]`).forEach((a) => {
      const i = Array.from(a.classList).find((c) => c.startsWith(L)) ?? "";
      a.classList.remove(i), a.classList.length || a.removeAttribute("class"), S.get(i)?.forEach((c, y) => {
        c === null ? a.removeAttribute(w[y]) : a.setAttribute(w[y], c);
      });
    }), f.forEach(([a, i]) => n.content.querySelectorAll(`${a} > ${i}:only-of-type`).forEach((c) => {
      c.textContent?.startsWith(`
`) || m(c);
    }));
    const [s, ...l] = Array.from(n.content.children);
    return d && s?.localName === "p" && l.length === 0 && m(s), n.innerHTML;
  };
  return {
    html: o.innerHTML,
    read: b
  };
}
function $(e, o = "") {
  if (e.parentElement?.querySelector(k)?.remove(), e.classList.remove("sr-only"), e.classList.add(...O.split(" ")), e.removeAttribute("aria-hidden"), e.rows = 10, !o) return;
  const t = document.createElement("p");
  t.id = `${e.id}-note`, t.className = "mt-2 text-sm text-gray-500", t.textContent = o, e.after(t), e.setAttribute("aria-describedby", `${e.getAttribute("aria-describedby") ?? ""} ${t.id}`.trim());
}
function j(e, o) {
  const { value: t, disabled: f, readOnly: d } = e, u = d || e.matches(":disabled"), m = H(t), b = e.parentElement?.querySelector(k);
  b && (b.id = `${e.id}-editor`);
  const r = o.getThemeClasses().wysiwyg;
  let n;
  try {
    Object.assign(e, {
      value: m.html,
      disabled: !1,
      readOnly: !1
    }), n = o.renderWysiwyg(e, {
      wrapper: r.wrapper,
      editor: [...r.editor, "dark:border-gray-700"],
      content: [
        "prose",
        "prose-sm",
        "dark:prose-invert",
        ...r.content,
        "dark:text-gray-300"
      ],
      toolbar: [
        ...r.toolbar,
        "flex-wrap",
        "dark:border-gray-700",
        "dark:bg-slate-800"
      ]
    });
  } finally {
    Object.assign(e, {
      value: t,
      disabled: f,
      readOnly: d
    });
  }
  const { tiptap: s, editor: l } = n, a = s.getHTML();
  if (t.trim() && T(m.read(a)) !== T(t)) {
    s.destroy(), $(e, C);
    return;
  }
  l.querySelectorAll("button").forEach((g) => {
    g.disabled = u, g.classList.add("dark:bg-slate-800", "dark:hover:bg-slate-700");
  }), u && (s.setEditable(!1, !1), l.classList.toggle("opacity-50", !d));
  const i = e.closest("[data-component]"), c = i?.querySelector("[data-relationship-error]");
  let y = !1;
  e.addEventListener("change", () => {
    const g = s.getHTML();
    if (e.value !== g) return;
    const v = g === a ? t : m.read(g);
    e.value = s.isEmpty ? "" : v, c && y && e.validity.valid && (y = !1, c.textContent = "");
  });
  const { dom: h } = s.view, p = {
    "aria-labelledby": e.labels?.[0]?.id,
    "aria-describedby": e.getAttribute("aria-describedby"),
    "aria-multiline": "true",
    "aria-required": String(e.required),
    "aria-readonly": String(u)
  };
  Object.entries(p).forEach(([g, v]) => {
    v && h.setAttribute(g, v);
  }), e.tabIndex = -1, e.addEventListener("focus", () => h.focus()), document.activeElement === e && h.focus(), e.addEventListener("invalid", () => {
    !c || i?.querySelector("[data-block-field-error]") || (y = !0, c.textContent = e.validationMessage);
  });
}
function E() {
  const e = window.FormgenRelationships;
  !e && document.readyState !== "complete" || document.querySelectorAll(N).forEach((o) => {
    o.setAttribute("data-wysiwyg-initialized", "true");
    try {
      e ? j(o, e) : $(o);
    } catch (t) {
      M.error("could not start the editor", t), $(o);
    }
  });
}
new MutationObserver(E).observe(document, {
  childList: !0,
  subtree: !0
});
window.addEventListener("DOMContentLoaded", E);
window.addEventListener("load", E);
E();
export {
  E as startRichText
};

//# sourceMappingURL=rich_text.js.map