const version = "v" + require("fs").readFileSync("reader/VERSION", "utf8").trim();
const fs = require("fs");
const js = require("esbuild").buildSync({
  entryPoints: ["reader/terminal.jsx"],
  define: { DAKOKU_VERSION: JSON.stringify(version) },
  bundle: true,
  write: false,
  jsx: "automatic",
  minify: true,
  legalComments: "inline",
}).outputFiles[0].text;
fs.writeFileSync(
  "reader/terminal.html",
  `<!doctype html><html lang="ja"><meta charset=utf-8><meta name="viewport" content="width=device-width,initial-scale=1"><title>Dakoku ${version} | RC-S300</title><style>
${fs.readFileSync("app/style.css", "utf8")}
.prompt{background:#e4f6f0;color:#075b50;border-radius:14px;font-size:clamp(20px,2vw,28px);font-weight:bold;display:flex;align-items:center;justify-content:center;gap:12px;flex-wrap:wrap;padding:22px;margin-top:24px;overflow-wrap:anywhere}
.prompt button{background:white;font-size:20px;border-radius:8px;padding:10px 20px}
.bad{background:#ffedeb;color:#952620}
.named-error{text-align:center;min-width:0;flex:1}.named-error strong{display:block;font-size:1.14em;margin-bottom:6px}
form input,form button{width:100%;font:inherit;font-size:24px;border-radius:12px;padding:16px}
form input{border:2px solid #65868b;margin-bottom:16px}
header button{font-size:17px}
${fs.readFileSync("reader/admin.css", "utf8")}
</style><div id="app"></div><script>${js}</script></html>`,
);
