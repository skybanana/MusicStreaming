import { createServer, request } from "node:http";
import { readFile } from "node:fs/promises";
import { createHash } from "node:crypto";

const port = Number(process.env.MANAGER_PORT || 18081);
const backend = new URL(process.env.MUSIC_API_URL || "http://localhost:18080");
const files = await Promise.all(
  ["../index.html", "app.js", "../style.css"].map((name) =>
    readFile(new URL(name, import.meta.url)),
  ),
);
const names = files.map(
  (file, index) =>
    `/${index === 1 ? "app" : "style"}.${createHash("sha256").update(file).digest("hex").slice(0, 12)}.${index === 1 ? "js" : "css"}`,
);
const html = files[0]
  .toString()
  .replace("/app.js", names[1])
  .replace("/style.css", names[2]);

// 로컬 화면을 제공하고 업로드를 음악 서버에 전달한다.
export const server = createServer((req, res) => {
  if (req.method === "POST" && req.url === "/api/songs") {
    const upstream = request(
      new URL("/api/songs", backend),
      {
        method: "POST",
        headers: {
          "content-type": req.headers["content-type"] || "",
          "content-length": req.headers["content-length"] || "",
        },
      },
      (response) => {
        res.writeHead(response.statusCode || 502, {
          "content-type":
            response.headers["content-type"] || "application/json",
        });
        response.pipe(res);
      },
    );
    upstream.on("error", () => {
      if (!res.headersSent)
        res.writeHead(502, { "content-type": "application/json" });
      res.end(
        JSON.stringify({
          error: { message: "음악 서버에 연결할 수 없습니다." },
        }),
      );
    });
    req.pipe(upstream);
    return;
  }
  if (req.method === "GET" && req.url === "/") {
    res.writeHead(200, {
      "content-type": "text/html; charset=utf-8",
      "cache-control": "no-cache",
    });
    res.end(html);
    return;
  }
  const index = names.indexOf(req.url ?? "");
  if (req.method === "GET" && index > 0) {
    res.writeHead(200, {
      "content-type":
        index === 1
          ? "text/javascript; charset=utf-8"
          : "text/css; charset=utf-8",
      "cache-control": "public, max-age=31536000, immutable",
    });
    res.end(files[index]);
    return;
  }
  res.writeHead(404).end();
}).listen(port, "127.0.0.1", () =>
  console.log(`Manager: http://127.0.0.1:${port}`),
);
