// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest'

// 테스트에서 사용한 전역 객체와 모듈을 정리한다.
afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    vi.resetModules()
})

it('파일에 없는 아티스트만 입력받아 다시 업로드한다', async () => {
    document.body.innerHTML = `
        <div id="drop-area"></div><input id="audio-file" type="file">
        <div id="upload-status"></div>
        <div id="selected-file" hidden></div><div id="processing-summary" hidden></div>
        <span id="selected-name"></span><span id="selected-size"></span><span id="selected-type"></span>
        <span id="progress-count"></span><span id="progress-percent"></span>
        <span id="stage-number"></span><span id="stage-title"></span><span id="stage-description"></span>
        <div class="progress-segments"><span></span><span></span><span></span><span></span></div>
        <ol class="processing-steps">${Array.from({ length: 4 }, () => '<li><strong>Step</strong><span class="step-status"></span><p>Details</p></li>').join('')}</ol>
        <form id="metadata-form" hidden>
            <div id="title-field"><input id="title"></div>
            <div id="artist-field"><input id="artist"></div>
        </form>`
    const fetch = vi
        .fn()
        .mockResolvedValueOnce({
            ok: false,
            json: async () => ({
                error: { code: 'MISSING_METADATA', message: '입력 필요' },
                title: '파일 제목',
                artist: '',
            }),
        })
        .mockResolvedValueOnce({
            ok: true,
            json: async () => ({ job_id: '1' }),
        })
        .mockResolvedValueOnce({
            ok: true,
            json: async () => ({ status: 'READY', error: null }),
        })
    vi.stubGlobal('fetch', fetch)
    await import('../src/main')
    const input = document.querySelector<HTMLInputElement>('#audio-file')!
    Object.defineProperty(input, 'files', {
        value: [new File(['audio'], 'track.mp3')],
    })
    input.dispatchEvent(new Event('change'))
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(1))
    await vi.waitFor(() =>
        expect(
            document.querySelector<HTMLElement>('#metadata-form')!.hidden
        ).toBe(false)
    )
    expect(document.querySelector<HTMLElement>('#title-field')!.hidden).toBe(
        true
    )
    expect(document.querySelector<HTMLElement>('#artist-field')!.hidden).toBe(
        false
    )
    document.querySelector<HTMLInputElement>('#artist')!.value = '음악가'
    document.querySelector('#metadata-form')!.dispatchEvent(new Event('submit'))
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(3))
    const form = fetch.mock.calls[1]![1].body as FormData
    expect(form.get('title')).toBe('파일 제목')
    expect(form.get('artist')).toBe('음악가')
})
