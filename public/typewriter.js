(function () {
  "use strict";

  var page = document.body.dataset.page;
  var data = (window.PORTFOLIO || {})[page];
  var title = document.getElementById("page-title");
  var content = document.getElementById("content");
  var footer = document.querySelector("footer");
  if (!data || !title || !content) return;

  var TITLE_DELAY = 45;
  var TITLE_PAUSE = 1500;
  var CONTENT_DURATION = 1000;
  var FRAME = 16;

  var cursor = document.createElement("span");
  cursor.className = "cursor";
  cursor.textContent = "█";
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

  function typeContent() {
    var fragment = document.createElement("template");
    fragment.innerHTML = data.html;
    content.appendChild(fragment.content);

    var nodes = textNodes(content);
    var originals = nodes.map(function (node) { return node.nodeValue; });
    var total = originals.reduce(function (sum, text) { return sum + text.length; }, 0);
    var perFrame = Math.max(1, Math.ceil(total / (CONTENT_DURATION / FRAME)));

    nodes.forEach(function (node) { node.nodeValue = ""; });

    return (async function () {
      for (var i = 0; i < nodes.length; i++) {
        var node = nodes[i];
        node.parentNode.insertBefore(cursor, node.nextSibling);
        var text = originals[i];
        for (var end = perFrame; end <= text.length; end += perFrame) {
          node.nodeValue = text.slice(0, end);
          await wait(FRAME);
        }
        node.nodeValue = text;
      }

      for (var j = nodes.length - 1; j >= 0; j--) {
        if (nodes[j].nodeValue.trim()) {
          nodes[j].parentNode.insertBefore(cursor, nodes[j].nextSibling);
          break;
        }
      }
    })();
  }

  async function run() {
    await typeTitle();
    await wait(TITLE_PAUSE);
    title.removeChild(cursor);
    await typeContent();
    if (footer) footer.classList.add("visible");
  }

  run();
})();
