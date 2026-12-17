/*
 * Links like Wikipedia's: the first mention of a term on a page links to the place that explains it. A term is a word
 * or phrase of the text ("snapshot", case-insensitive) or a config key or command in `code` (`zfs allow`, exact). Not
 * linked: mentions on the page the term points to, in headings, code blocks and existing links.
 *
 * Targets are paths of the site (as in the address bar after /zfs-file-history/<version>/), with an anchor. `just docs` checks
 * that each one exists (scripts/check-terms.py), so keep the TERMS block valid JSON.
 */

// in a scope of its own: the scripts of the site share the global one
(() => {
  // TERMS-BEGIN
  const TERMS = {
    "text": {
      "sudoers rule": "configuration/permissions/#sudoers-rules",
      "sudoers rules": "configuration/permissions/#sudoers-rules",
      "delegated permissions": "configuration/permissions/#delegated-permissions",
      "delegated permission": "configuration/permissions/#delegated-permissions",
      "live updates": "configuration/permissions/#sudoers-rules",
      "command menu": "reference/keys/#everywhere",
      "data errors": "guides/damaged-files/",
      "damaged files": "guides/damaged-files/",
      "scrub": "guides/pools/#actions",
      "TRIM": "guides/pools/#actions",
      "SMART values": "guides/disks/#smart",
      "SMART health": "guides/disks/#smart",
      "held": "guides/snapshots/#hold-and-release",
      "hold": "guides/snapshots/#hold-and-release",
      "clone": "guides/snapshots/#clone",
      "roll back": "guides/snapshots/#roll-back",
      "rolling back": "guides/snapshots/#roll-back",
      "history of a file": "guides/file-history/",
      "history of the file": "guides/file-history/",
      "history of a folder": "guides/file-history/#the-history-of-a-folder",
      "history of a pool": "guides/pool-history/",
      "history of the pools": "guides/pool-history/",
      "diff viewer": "guides/file-history/#compare-in-a-diff-viewer",
      "Found in": "how-it-works/#a-folder-compared-with-a-snapshot",
      "last session": "configuration/#restoresession",
      "state file": "reference/files/#state-file",
      "log file": "reference/files/#log-file",
      "alert": "guides/pools/#activities-and-alerts",
      "alerts": "guides/pools/#activities-and-alerts"
    },
    "code": {
      "zfs allow": "configuration/permissions/#delegated-permissions",
      "zfs-file-history setup": "reference/cli/#zfs-file-history-setup",
      "--fresh": "reference/cli/#zfs-file-history",
      "--config": "reference/cli/#zfs-file-history",
      "restoreSession": "configuration/#restoresession",
      "drivetemp": "guides/disks/#temperatures",
      ".zfs/snapshot": "how-it-works/#snapshots-are-folders",
      "ctrl+r": "guides/restore/#restore-it",
      "smartctl": "guides/disks/#smart"
    }
  };
  // TERMS-END

  const SKIP = "pre, a, h1, h2, h3, h4, h5, h6, .headerlink";

  function escape(text) {
    return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  }

  // the root of this version of the site, from the theme's link to the home page (/zfs-file-history/dev/, or / in a preview)
  function siteRoot() {
    const home = document.querySelector("a.md-logo");
    return home ? new URL(home.getAttribute("href"), location.href) : new URL("/", location.href);
  }

  function link(root, target, child) {
    const a = document.createElement("a");
    a.href = new URL(target, root).href;
    a.className = "zfh-term";
    a.append(child);
    return a;
  }

  function linkPage() {
    const article = document.querySelector(".md-content article");
    if (!article) return;
    const root = siteRoot();
    const page = (path) => path.replace(/index\.html$/, "");
    const here = page(location.pathname);
    const onThisPage = (target) => page(new URL(target, root).pathname) === here;

    // config keys and commands in code, by their exact text
    const linkedCode = new Set();
    for (const code of article.querySelectorAll("code")) {
      if (code.closest(SKIP)) continue;
      const key = code.textContent.trim();
      const target = TERMS.code[key];
      if (!target || linkedCode.has(key) || onThisPage(target)) continue;
      linkedCode.add(key);
      code.replaceWith(link(root, target, code.cloneNode(true)));
    }

    // words and phrases of the text, longest first, case-insensitive, whole words
    const lookup = Object.fromEntries(Object.entries(TERMS.text).map(([k, v]) => [k.toLowerCase(), v]));
    const phrases = Object.keys(lookup).sort((a, b) => b.length - a.length);
    const pattern = new RegExp(`\\b(${phrases.map(escape).join("|")})\\b`, "i");
    const linked = new Set();
    const walker = document.createTreeWalker(article, NodeFilter.SHOW_TEXT, {
      acceptNode: (node) =>
        node.parentElement.closest(SKIP + ", code") ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT,
    });
    const nodes = [];
    while (walker.nextNode()) nodes.push(walker.currentNode);
    for (let node of nodes) {
      let match;
      while (node && (match = pattern.exec(node.nodeValue))) {
        const phrase = match[1].toLowerCase();
        const target = lookup[phrase];
        const end = match.index + match[1].length;
        if (linked.has(phrase) || onThisPage(target)) {
          // look on behind this mention
          node = end < node.nodeValue.length ? node.splitText(end) : null;
          continue;
        }
        linked.add(phrase);
        const word = node.splitText(match.index);
        const rest = word.length > match[1].length ? word.splitText(match[1].length) : null;
        word.replaceWith(link(root, target, word.cloneNode()));
        node = rest;
      }
    }
  }

  // on every page, also those loaded without a reload (navigation.instant)
  if (typeof document$ !== "undefined") {
    document$.subscribe(linkPage);
  } else {
    document.addEventListener("DOMContentLoaded", linkPage);
  }
})();
