const fs = require("fs"),
  es = require("esbuild");
const read = (f) => fs.readFileSync(f, "utf8");
const route = read("app/api/route.ts");
const rules = route.slice(
  route.indexOf("    if (last?.action"),
  route.indexOf('    db.prepare("INSERT'),
);
if (!rules.includes("すでに打刻済みです"))
  throw Error("Check offline rule extraction");
const src =
  read("app/page.tsx").replaceAll('fetch("/api"', 'demo("/api"') +
  `
import {createRoot} from "react-dom/client"
let records=[]
try{ records=JSON.parse(localStorage.getItem("dakoku-preview-v1")||"[]") }catch{}
async function demo(url,options){
 const now=Date.now()
 if(!options.body)return Response.json({now,records})
 const {card,action}=JSON.parse(options.body)
 const error=message=>Response.json({message},{status:409})
 const last=records.find(r=>r.card===card)
 ${rules}
 records.unshift({card,action,time:now})
 try{localStorage.setItem("dakoku-preview-v1",JSON.stringify(records))}catch{}
 return Response.json({time:now})
}
createRoot(document.getElementById('app')).render(<Page/>)
`;
const js = es.buildSync({
  stdin: { contents: src, resolveDir: process.cwd() + "/app", loader: "tsx" },
  jsx: "automatic",
  bundle: true,
  write: false,
  minify: true,
  legalComments: "inline",
}).outputFiles[0].text;
fs.writeFileSync(
  "Dakoku.html",
  '<!DOCTYPE html><html lang="ja"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Dakoku | オフライン体験版</title><style>' +
    read("app/style.css") +
    '</style><div id="app"></div><script>' +
    js +
    "</script></html>",
);
