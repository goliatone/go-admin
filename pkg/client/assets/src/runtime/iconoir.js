// The build inserts only catalog names missing from the shell stylesheet.
// Ignore unrelated class changes and unknown names. Load the catalog at most once.
(() => {
  const catalog = new URL('iconoir.css', document.currentScript.src);
  const other = new Set('__OTHER_ICONS__'.split(' '));
  const needsCatalog = element => {
    for (const name of element.classList) {
      if (name.startsWith('iconoir-') && other.has(name.slice(8))) return true;
    }
    return false;
  };

  function check(element, subtree) {
    if (!(element instanceof Element)) return false;
    if (!needsCatalog(element) && !(subtree &&
        Array.from(element.querySelectorAll('[class*="iconoir-"]')).some(needsCatalog))) return false;
    observer.disconnect();
    const link = document.createElement('link');
    link.rel = 'stylesheet';
    link.href = catalog.href;
    document.head.appendChild(link);
    return true;
  }

  const observer = new MutationObserver(records => {
    for (const record of records) {
      if (record.type === 'attributes' && check(record.target, false)) return;
      for (const node of record.addedNodes) {
        if (check(node, true)) return;
      }
    }
  });
  if (!check(document.documentElement, true)) {
    observer.observe(document.documentElement, {
      childList: true, subtree: true, attributes: true, attributeFilter: ['class'],
    });
  }
})();
