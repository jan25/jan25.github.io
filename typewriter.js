(function () {
  "use strict";

  var page = document.body.dataset.page;
  var data = (window.PORTFOLIO || {})[page];
  var title = document.getElementById("page-title");
  var content = document.getElementById("content");
  var footer = document.querySelector("footer");
  if (!data || !title || !content) return;

  var TITLE_DELAY = 45;
  var TITLE_PAUSE = 2000;
  var CONTENT_FADE = 1000;

  var cursor = document.createElement("span");
  cursor.className = "cursor";
  cursor.setAttribute("aria-hidden", "true");

  function wait(ms) {
    return new Promise(function (resolve) { setTimeout(resolve, ms); });
  }

  function textNodes(root) {
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    var nodes = [];
    while (walker.nextNode()) nodes.push(walker.currentNode);
    return nodes;
  }

  function typeTitle() {
    var node = document.createTextNode("");
    title.appendChild(node);
    title.appendChild(cursor);
    return (async function () {
      for (var i = 0; i < data.title.length; i++) {
        node.nodeValue = data.title.slice(0, i + 1);
        await wait(TITLE_DELAY);
      }
    })();
  }

  function placeCursor() {
    var nodes = textNodes(content);
    for (var i = nodes.length - 1; i >= 0; i--) {
      if (nodes[i].nodeValue.trim()) {
        nodes[i].parentNode.insertBefore(cursor, nodes[i].nextSibling);
        return;
      }
    }
    content.appendChild(cursor);
  }

  function showContent() {
    var fragment = document.createElement("template");
    fragment.innerHTML = data.html;
    content.appendChild(fragment.content);
    placeCursor();
    content.classList.add("visible");
  }

  async function run() {
    await typeTitle();
    await wait(TITLE_PAUSE);
    title.removeChild(cursor);
    showContent();
    await wait(CONTENT_FADE);
    if (footer) footer.classList.add("visible");
  }

  run();
})();
