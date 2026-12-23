(function (global) {
  "use strict";

  var script = document.currentScript;
  var scriptBaseUrl =
    script && script.src
      ? new URL(".", script.src).href.replace(/\/+$/, "")
      : global.location.origin;

  var QUERY_KEYS = {
    fromChain: "from_chain",
    toChain: "to_chain",
    fromToken: "from_token",
    toToken: "to_token",
    amount: "amount",
    recipient: "recipient",
    strategy: "strategy",
    title: "title",
    brandName: "brand_name",
    brandLogo: "brand_logo",
    accent: "accent",
    accent2: "accent2",
    history: "history",
    transparent: "transparent",
    disclaimer: "disclaimer",
    parentOrigin: "parent_origin",
  };

  function trimTrailingSlash(value) {
    return String(value || "").replace(/\/+$/, "");
  }

  function parseBoolean(value) {
    if (value === undefined || value === null) return undefined;
    if (typeof value === "boolean") return value;
    var text = String(value).trim().toLowerCase();
    if (text === "" || text === "1" || text === "true" || text === "yes" || text === "on") {
      return true;
    }
    if (text === "0" || text === "false" || text === "no" || text === "off") {
      return false;
    }
    return undefined;
  }

  function buildEmbedUrl(baseUrl, options, parentOrigin) {
    var base = trimTrailingSlash(
      baseUrl || scriptBaseUrl || global.location.origin,
    );
    var url;
    try {
      url = new URL(base + "/embed", global.location.href);
    } catch {
      throw new Error("SwapEmbed: invalid baseUrl");
    }

    Object.keys(QUERY_KEYS).forEach(function (key) {
      if (key === "parentOrigin") return;
      var value = options[key];
      if (value === undefined || value === null) return;
      if (typeof value === "boolean") {
        url.searchParams.set(QUERY_KEYS[key], value ? "1" : "0");
        return;
      }
      var text = String(value).trim();
      if (!text && key !== "title") return;
      url.searchParams.set(QUERY_KEYS[key], text);
    });

    var origin =
      typeof parentOrigin === "string" && parentOrigin.trim()
        ? parentOrigin.trim()
        : global.location.origin;
    url.searchParams.set("parent_origin", origin);
    return { url: url.toString(), origin: url.origin };
  }

  function resolveTarget(target) {
    if (typeof target === "string") return document.querySelector(target);
    return target;
  }

  function parseDataOptions(element) {
    var dataset = element.dataset || {};
    var options = {};
    Object.keys(QUERY_KEYS).forEach(function (key) {
      if (dataset[key] !== undefined) options[key] = dataset[key];
    });
    if (dataset.baseUrl) options.baseUrl = dataset.baseUrl;
    if (dataset.height) options.height = Number(dataset.height);
    if (dataset.iframeTitle) options.iframeTitle = dataset.iframeTitle;
    ["history", "transparent", "disclaimer"].forEach(function (key) {
      if (dataset[key] !== undefined) {
        var parsed = parseBoolean(dataset[key]);
        if (parsed !== undefined) options[key] = parsed;
      }
    });
    return options;
  }

  function mount(target, options) {
    var host = resolveTarget(target);
    if (!host) throw new Error("SwapEmbed: target element not found");
    if (host.__swapEmbedInstance) return host.__swapEmbedInstance;

    options = options || {};
    var embed = buildEmbedUrl(
      options.baseUrl,
      options,
      options.parentOrigin || global.location.origin,
    );
    var iframe = document.createElement("iframe");
    iframe.title = options.iframeTitle || "Swap widget";
    iframe.src = embed.url;
    iframe.setAttribute("allow", "clipboard-write");

    var initialHeight = Number(options.height);
    iframe.style.width = "100%";
    iframe.style.border = "0";
    iframe.style.display = "block";
    iframe.style.height =
      (Number.isFinite(initialHeight) && initialHeight > 0
        ? Math.ceil(initialHeight)
        : 640) + "px";

    host.appendChild(iframe);

    function invoke(callback, value) {
      if (typeof callback !== "function") return;
      try {
        callback(value);
      } catch (error) {
        if (global.console) global.console.error("SwapEmbed callback error:", error);
      }
    }

    function onMessage(event) {
      if (event.origin !== embed.origin) return;
      if (event.source !== iframe.contentWindow) return;
      var message = event.data;
      if (!message || typeof message !== "object") return;

      switch (message.type) {
        case "swap:ready":
          invoke(options.onReady, message);
          break;
        case "swap:resize": {
          var height = Number(message.height);
          if (Number.isFinite(height) && height > 0) {
            var nextHeight = Math.ceil(height);
            iframe.style.height = nextHeight + "px";
            invoke(options.onResize, nextHeight);
          }
          break;
        }
        case "swap:quote":
          invoke(options.onQuote, message.quote || null);
          break;
        case "swap:tracked":
          invoke(options.onTracked, message.record || null);
          break;
      }
    }

    global.addEventListener("message", onMessage);

    var controller = {
      iframe: iframe,
      element: iframe,
      destroy: function () {
        global.removeEventListener("message", onMessage);
        if (iframe.parentNode) iframe.parentNode.removeChild(iframe);
        try {
          delete host.__swapEmbedInstance;
        } catch {
          host.__swapEmbedInstance = null;
        }
      },
    };
    host.__swapEmbedInstance = controller;
    return controller;
  }

  function autoMount(root) {
    var scope = root || document;
    var hosts = scope.querySelectorAll("[data-swap-embed]");
    var controllers = [];
    for (var index = 0; index < hosts.length; index += 1) {
      var host = hosts[index];
      if (host.__swapEmbedInstance) {
        controllers.push(host.__swapEmbedInstance);
        continue;
      }
      try {
        controllers.push(mount(host, parseDataOptions(host)));
      } catch (error) {
        if (global.console) global.console.error("SwapEmbed auto-mount error:", error);
      }
    }
    return controllers;
  }

  var api = {
    mount: mount,
    autoMount: autoMount,
    scriptBaseUrl: scriptBaseUrl,
    version: "1.0.0",
  };

  global.SwapEmbed = api;
  if (typeof module === "object" && module.exports) {
    module.exports = api;
  }

  function boot() {
    autoMount(document);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})(typeof window !== "undefined" ? window : this);
