// Publish already built Windows files and their checksums to the preview.
const fs = require("node:fs");
const crypto = require("node:crypto");
const { execFileSync } = require("node:child_process");
const version = fs.readFileSync("reader/VERSION", "utf8").trim();
if (!/^\d+\.\d+\.\d+$/.test(version)) throw Error("invalid version");
const name = "Dakoku-v" + version;
const archive = "public/" + name + ".zip";
const exe = execFileSync("unzip", ["-p", archive, name + ".exe"], {
  maxBuffer: 64 * 1024 * 1024,
});
if (exe.toString("ascii", 0, 2) !== "MZ")
  throw Error("missing Windows executable");
const hash = (data) => crypto.createHash("sha256").update(data).digest("hex");
fs.writeFileSync("public/" + name + ".exe", exe);
fs.writeFileSync(
  "public/dakoku-release.json",
  JSON.stringify({
    version,
    exe: hash(exe),
    zip: hash(fs.readFileSync(archive)),
  }),
);
