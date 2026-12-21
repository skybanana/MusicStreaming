const dropArea = document.querySelector<HTMLElement>('#drop-area')!
const fileInput = document.querySelector<HTMLInputElement>('#audio-file')!
const status = document.querySelector<HTMLElement>('#upload-status')!
const title = document.querySelector<HTMLInputElement>('#title')!
const artist = document.querySelector<HTMLInputElement>('#artist')!
const metadataForm = document.querySelector<HTMLFormElement>('#metadata-form')!
const titleField = document.querySelector<HTMLElement>('#title-field')!
const artistField = document.querySelector<HTMLElement>('#artist-field')!
let selectedFile: File | null = null

// 서버에서 확인된 완료 단계와 현재 작업을 진행 패널에 표시한다.
function showProgress(completed: number, failed = false): void {
    const steps = document.querySelectorAll<HTMLElement>('.processing-steps li')
    const segments = document.querySelectorAll<HTMLElement>(
        '.progress-segments span'
    )
    document.querySelector<HTMLElement>('#progress-count')!.textContent =
        `${completed} of 4 steps complete`
    document.querySelector<HTMLElement>('#progress-percent')!.textContent =
        `${completed * 25}%`
    steps.forEach((step, index) => {
        const active = index === completed && completed < 4
        step.classList.toggle('active', active && !failed)
        step.querySelector<HTMLElement>('.step-status')!.textContent =
            index < completed
                ? 'Complete'
                : active
                  ? failed
                      ? 'Failed'
                      : 'In progress'
                  : 'Waiting'
        segments[index]?.classList.toggle('complete', index < completed)
    })
    if (completed < 4) {
        document.querySelector<HTMLElement>('#stage-number')!.textContent =
            `STEP 0${completed + 1} / 04`
        document.querySelector<HTMLElement>('#stage-title')!.textContent =
            steps[completed]!.querySelector('strong')!.textContent
        document.querySelector<HTMLElement>('#stage-description')!.textContent =
            steps[completed]!.querySelector('p')!.textContent
    } else {
        document.querySelector<HTMLElement>('#stage-title')!.textContent =
            'Track registration complete'
        document.querySelector<HTMLElement>('#stage-description')!.textContent =
            'Your track is ready to play.'
    }
}

// 선택한 원본 파일을 서버에 업로드하고 결과를 표시한다.
async function uploadFile(file: File): Promise<void> {
    const form = new FormData()
    form.append('file', file)
    form.append('title', title.value)
    form.append('artist', artist.value)
    status.textContent = `Uploading ${file.name}...`
    showProgress(0)
    try {
        const response = await fetch('/api/songs', {
            method: 'POST',
            body: form,
        })
        const result: {
            job_id?: string
            title?: string
            artist?: string
            error?: { code: string; message: string }
        } = await response.json()
        if (result.error?.code === 'MISSING_METADATA') {
            title.value = result.title ?? ''
            artist.value = result.artist ?? ''
            titleField.hidden = Boolean(title.value)
            artistField.hidden = Boolean(artist.value)
            title.required = !titleField.hidden
            artist.required = !artistField.hidden
            metadataForm.hidden = false
            status.textContent = result.error.message
            return
        }
        if (!response.ok || !result.job_id) {
            status.textContent = result.error?.message ?? 'Upload failed.'
            return
        }
        while (true) {
            const jobResponse = await fetch(
                `/api/upload-jobs/${encodeURIComponent(result.job_id)}`
            )
            if (!jobResponse.ok) throw new Error('Unable to load job')
            const job: {
                status: string
                completed_stage: string | null
                error: { message: string } | null
            } = await jobResponse.json()
            const completed =
                [
                    'ORIGINAL_SAVED',
                    'TRANSCODED',
                    'METADATA_SAVED',
                    'REGISTERED',
                ].indexOf(job.completed_stage ?? '') + 1
            showProgress(completed, job.status === 'FAILED')
            status.textContent = `${file.name}: ${job.status}`
            if (job.status === 'FAILED') {
                status.textContent = job.error?.message ?? 'Conversion failed.'
                return
            }
            if (job.status === 'READY') return
            await new Promise((resolve) => setTimeout(resolve, 3000))
        }
    } catch {
        status.textContent = 'Upload failed. Please try again.'
    }
}

fileInput.addEventListener('change', () => {
    const file = fileInput.files?.[0]
    if (file) {
        selectedFile = file
        dropArea.hidden = true
        document.querySelector<HTMLElement>('#selected-file')!.hidden = false
        document.querySelector<HTMLElement>('#processing-summary')!.hidden =
            false
        document.querySelector<HTMLElement>('#selected-name')!.textContent =
            file.name
        document.querySelector<HTMLElement>('#selected-size')!.textContent =
            `${(file.size / 1024 / 1024).toFixed(1)} MB`
        document.querySelector<HTMLElement>('#selected-type')!.textContent =
            file.name.split('.').pop()?.toUpperCase() ?? ''
        title.value = ''
        artist.value = ''
        metadataForm.hidden = true
        void uploadFile(file)
    }
    fileInput.value = ''
})

dropArea.addEventListener('dragover', (event) => event.preventDefault())
dropArea.addEventListener('drop', (event) => {
    event.preventDefault()
    const file = event.dataTransfer?.files[0]
    if (file) {
        selectedFile = file
        dropArea.hidden = true
        document.querySelector<HTMLElement>('#selected-file')!.hidden = false
        document.querySelector<HTMLElement>('#processing-summary')!.hidden =
            false
        document.querySelector<HTMLElement>('#selected-name')!.textContent =
            file.name
        document.querySelector<HTMLElement>('#selected-size')!.textContent =
            `${(file.size / 1024 / 1024).toFixed(1)} MB`
        document.querySelector<HTMLElement>('#selected-type')!.textContent =
            file.name.split('.').pop()?.toUpperCase() ?? ''
        title.value = ''
        artist.value = ''
        metadataForm.hidden = true
        void uploadFile(file)
    }
})

metadataForm.addEventListener('submit', (event) => {
    event.preventDefault()
    if (selectedFile) {
        metadataForm.hidden = true
        void uploadFile(selectedFile)
    }
})
