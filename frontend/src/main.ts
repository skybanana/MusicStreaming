const dropArea = document.querySelector<HTMLElement>('#drop-area')!
const fileInput = document.querySelector<HTMLInputElement>('#audio-file')!
const status = document.querySelector<HTMLElement>('#upload-status')!
const title = document.querySelector<HTMLInputElement>('#title')!
const artist = document.querySelector<HTMLInputElement>('#artist')!

// 선택한 원본 파일을 서버에 업로드하고 결과를 표시한다.
async function uploadFile(file: File): Promise<void> {
    const form = new FormData()
    form.append('file', file)
    form.append('title', title.value)
    form.append('artist', artist.value)
    status.textContent = `Uploading ${file.name}...`
    try {
        const response = await fetch('/api/songs', {
            method: 'POST',
            body: form,
        })
        const result: { error?: { message: string } } = await response.json()
        status.textContent = response.ok
            ? `Uploaded ${file.name}. Waiting for conversion.`
            : (result.error?.message ?? 'Upload failed.')
    } catch {
        status.textContent = 'Upload failed. Please try again.'
    }
}

fileInput.addEventListener('change', () => {
    const file = fileInput.files?.[0]
    if (file) void uploadFile(file)
    fileInput.value = ''
})

dropArea.addEventListener('dragover', (event) => event.preventDefault())
dropArea.addEventListener('drop', (event) => {
    event.preventDefault()
    const file = event.dataTransfer?.files[0]
    if (file) void uploadFile(file)
})
