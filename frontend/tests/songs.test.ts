// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

// 목록 화면에 필요한 DOM과 재생 API를 준비한다.
beforeEach(() => {
    vi.useFakeTimers()
    document.body.innerHTML = `
        <div class="song-list"></div>
        <span id="playback-status"></span>
        <audio id="audio-player"></audio>
    `
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue(undefined)
})

// 테스트가 만든 타이머와 전역 모의 객체를 정리한다.
afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    vi.resetModules()
})

describe('음악 목록', () => {
    it('DB 목록의 제목, 아티스트와 상태를 표시하고 준비된 곡을 재생한다', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn().mockResolvedValue({
                ok: true,
                json: async () => [
                    {
                        id: 'ready',
                        title: '첫 곡',
                        artist: '음악가',
                        status: 'READY',
                    },
                    {
                        id: 'pending',
                        title: '변환 중',
                        artist: '음악가',
                        status: 'PROCESSING',
                    },
                ],
            })
        )
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)

        const rows = document.querySelectorAll<HTMLButtonElement>('.song-row')
        expect(rows).toHaveLength(2)
        expect(rows[0]?.textContent).toContain('첫 곡')
        expect(rows[0]?.textContent).toContain('음악가')
        expect(rows[1]?.disabled).toBe(true)
        expect(rows[1]?.textContent).toContain('PROCESSING')
        rows[0]?.click()
        expect(HTMLMediaElement.prototype.play).toHaveBeenCalledOnce()
        expect(document.querySelector('audio')?.getAttribute('src')).toBe(
            '/api/songs/ready/audio'
        )
        expect(rows[0]?.classList.contains('is-selected')).toBe(true)

        rows[0]?.focus()
        await vi.advanceTimersByTimeAsync(3000)
        expect(document.activeElement).toBe(rows[0])
    })

    it('빈 목록과 조회 실패를 구분해 표시한다', async () => {
        const fetch = vi
            .fn()
            .mockResolvedValueOnce({ ok: true, json: async () => [] })
            .mockResolvedValueOnce({ ok: false })
        vi.stubGlobal('fetch', fetch)
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)
        expect(document.querySelector('.song-list')?.textContent).toBe(
            '등록된 곡이 없습니다.'
        )
        await vi.advanceTimersByTimeAsync(3000)
        expect(document.querySelector('.song-list')?.textContent).toBe(
            '곡 목록을 불러올 수 없습니다.'
        )
    })
})
