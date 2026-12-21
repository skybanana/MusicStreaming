const folder = document.querySelector<HTMLInputElement>("#folder")!;
const upload = document.querySelector<HTMLButtonElement>("#upload")!;
const list = document.querySelector<HTMLElement>("#list")!;
const summary = document.querySelector<HTMLElement>("#summary")!;
let items: {
  file: File;
  row: HTMLDivElement;
  status: HTMLSpanElement;
  title: HTMLInputElement;
  artist: HTMLInputElement;
  done: boolean;
}[] = [];

// 지원되는 음원을 골라 편집 가능한 목록으로 표시한다.
folder.addEventListener("change", () => {
  items = Array.from(folder.files ?? [])
    .filter((file) => /\.(wav|flac|mp3|ogg)$/i.test(file.name))
    .map((file) => {
      const row = document.createElement("div");
      row.className = "row";
      const head = document.createElement("div");
      head.className = "row-head";
      const name = document.createElement("strong");
      name.textContent = file.webkitRelativePath || file.name;
      const status = document.createElement("span");
      status.className = "status";
      status.textContent = "대기";
      head.append(name, status);
      const fields = document.createElement("div");
      fields.className = "fields";
      const title = document.createElement("input");
      title.placeholder = "제목 (태그 사용 시 비워두기)";
      title.setAttribute("aria-label", `${file.name} 제목`);
      const artist = document.createElement("input");
      artist.placeholder = "아티스트 (태그 사용 시 비워두기)";
      artist.setAttribute("aria-label", `${file.name} 아티스트`);
      fields.append(title, artist);
      row.append(head, fields);
      return { file, row, status, title, artist, done: false };
    });
  list.replaceChildren(...items.map((item) => item.row));
  summary.textContent = `${items.length}개 음원 선택됨`;
  upload.disabled = items.length === 0;
  upload.textContent = "업로드 시작";
});

// 접수되지 않은 파일을 순서대로 전송하고 결과를 표시한다.
upload.addEventListener("click", async () => {
  upload.disabled = true;
  folder.disabled = true;
  for (const item of items) {
    if (item.done) continue;
    item.status.textContent = "업로드 중";
    const form = new FormData();
    form.append("file", item.file);
    form.append("title", item.title.value);
    form.append("artist", item.artist.value);
    try {
      const response = await fetch("/api/songs", {
        method: "POST",
        body: form,
      });
      const result: {
        title?: string;
        artist?: string;
        error?: { message?: string };
      } = await response.json();
      if (response.ok) {
        item.done = true;
        item.status.textContent = "접수 완료";
        item.title.disabled = true;
        item.artist.disabled = true;
      } else {
        if (result.title) item.title.value = result.title;
        if (result.artist) item.artist.value = result.artist;
        item.status.textContent = result.error?.message || "업로드 실패";
      }
    } catch {
      item.status.textContent = "서버 연결 실패";
    }
    summary.textContent = `${items.filter((entry) => entry.done).length} / ${items.length}개 접수 완료`;
  }
  folder.disabled = false;
  upload.disabled = items.every((item) => item.done);
  upload.textContent = "실패 항목 다시 시도";
});
