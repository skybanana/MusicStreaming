// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

// 목록 화면에 필요한 DOM과 재생 API를 준비한다.
beforeEach(() => {
    vi.useFakeTimers()
    document.body.innerHTML = `
        <main class="main-content"><div class="song-list"></div></main>
        <footer class="player" hidden><span id="playback-status"></span>
        <span id="player-title"></span><span id="player-artist"></span>
        <input id="player-progress"><input id="player-volume" type="range" min="0" max="1" step="0.01" value="1"><button id="player-mute"></button><span id="player-time"></span>
        <button id="player-toggle"></button><button id="player-shuffle"></button>
        <button id="player-repeat"></button><button id="player-previous"></button><button id="player-next"></button></footer>
        <audio id="audio-player"></audio>
    `
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue(undefined)
    vi.spyOn(HTMLMediaElement.prototype, 'canPlayType').mockReturnValue(
        'probably'
    )
})

// 테스트가 만든 타이머와 전역 모의 객체를 정리한다.
afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    vi.resetModules()
    localStorage.clear()
})

describe('음악 목록', () => {
    it('처음 10곡을 불러오고 목록을 내리면 다음 곡을 불러온다', async () => {
        const songs = Array.from({ length: 11 }, (_, index) => ({
            id: String(index),
            title: `곡 ${index}`,
            artist: '가수',
            duration_seconds: 60,
        }))
        const fetch = vi.fn(async (url: string) => ({
            ok: true,
            json: async () =>
                url.includes('offset=10')
                    ? songs.slice(10)
                    : songs.slice(0, 10),
        }))
        vi.stubGlobal('fetch', fetch)
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)
        expect(document.querySelectorAll('.song-row')).toHaveLength(10)
        const main = document.querySelector<HTMLElement>('.main-content')!
        Object.defineProperties(main, {
            clientHeight: { value: 100 },
            scrollHeight: { value: 300 },
        })
        main.scrollTop = 100
        main.dispatchEvent(new Event('scroll'))
        await vi.advanceTimersByTimeAsync(0)
        expect(fetch).toHaveBeenCalledTimes(1)
        main.scrollTop = 200
        main.dispatchEvent(new Event('scroll'))
        await vi.advanceTimersByTimeAsync(0)
        expect(fetch).toHaveBeenCalledWith('/api/songs?offset=10')
        expect(document.querySelectorAll('.song-row')).toHaveLength(11)
    })

    it('저장된 음량을 복원하고 음소거와 음량 변경을 적용한다', async () => {
        localStorage.setItem('player-volume', '0.4')
        vi.stubGlobal(
            'fetch',
            vi.fn().mockResolvedValue({ ok: true, json: async () => [] })
        )
        await import('../src/songs')
        const audio = document.querySelector('audio')!
        const volume =
            document.querySelector<HTMLInputElement>('#player-volume')!
        const mute = document.querySelector<HTMLButtonElement>('#player-mute')!
        expect(audio.volume).toBe(0.4)
        expect(volume.value).toBe('0.4')
        mute.click()
        expect(audio.muted).toBe(true)
        expect(mute.getAttribute('aria-pressed')).toBe('true')
        mute.click()
        expect(audio.muted).toBe(false)
        expect(audio.volume).toBe(0.4)
        mute.click()
        volume.value = '0.7'
        volume.dispatchEvent(new Event('input'))
        expect(audio.muted).toBe(false)
        expect(audio.volume).toBe(0.7)
        expect(localStorage.getItem('player-volume')).toBe('0.7')
    })
    it('곡의 제목, 아티스트와 길이를 표시하고 재생을 전환한다', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn().mockResolvedValue({
                ok: true,
                json: async () => [
                    {
                        id: 'ready',
                        title: '첫 곡',
                        artist: '음악가',
                        duration_seconds: 247.5,
                    },
                ],
            })
        )
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)

        const rows = document.querySelectorAll<HTMLButtonElement>('.song-row')
        expect(rows).toHaveLength(1)
        expect(rows[0]?.textContent).toContain('첫 곡')
        expect(rows[0]?.textContent).toContain('음악가')
        expect(rows[0]?.textContent).toContain('4:07')
        expect(rows[0]?.querySelector('.song-status')).toBeNull()
        rows[0]?.click()
        expect(HTMLMediaElement.prototype.play).toHaveBeenCalledOnce()
        expect(document.querySelector('audio')?.getAttribute('src')).toBe(
            '/api/songs/ready/hls/index.m3u8'
        )
        expect(rows[0]?.classList.contains('is-selected')).toBe(true)

        const audio = document.querySelector('audio')!
        const paused = vi.spyOn(audio, 'paused', 'get').mockReturnValue(false)
        const pause = vi.spyOn(audio, 'pause').mockImplementation(() => {})
        rows[0]?.click()
        expect(pause).toHaveBeenCalledOnce()
        paused.mockReturnValue(true)
        rows[0]?.click()
        expect(HTMLMediaElement.prototype.play).toHaveBeenCalledTimes(2)
        expect(audio.getAttribute('src')).toBe(
            '/api/songs/ready/hls/index.m3u8'
        )

        rows[0]?.focus()
        await vi.advanceTimersByTimeAsync(3000)
        expect(document.activeElement).toBe(rows[0])
    })

    it('기본 HLS가 없는 브라우저에서 hls.js로 재생목록을 연결한다', async () => {
        const loadSource = vi.fn()
        const attachMedia = vi.fn()
        class MockHls {
            static Events = { ERROR: 'error' }
            static isSupported(): boolean {
                return true
            }
            on(): void {
                /* 이벤트 등록 */
            }
            loadSource = loadSource
            attachMedia = attachMedia
        }
        vi.stubGlobal('Hls', MockHls)
        vi.mocked(HTMLMediaElement.prototype.canPlayType).mockReturnValue('')
        vi.stubGlobal(
            'fetch',
            vi.fn().mockResolvedValue({
                ok: true,
                json: async () => [
                    {
                        id: 'ready',
                        title: '곡',
                        artist: '가수',
                        duration_seconds: 90,
                    },
                ],
            })
        )
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)
        document.querySelector<HTMLButtonElement>('.song-row')?.click()
        expect(loadSource).toHaveBeenCalledWith(
            '/api/songs/ready/hls/index.m3u8'
        )
        expect(attachMedia).toHaveBeenCalledWith(
            document.querySelector('audio')
        )
    })

    it('세그먼트 경계로 이동하고 첫 세그먼트와 마지막 세그먼트에서 곡을 전환한다', async () => {
        const songs = [
            { id: 'one', title: '첫 곡', artist: '가수', duration_seconds: 15 },
            {
                id: 'two',
                title: '두 번째',
                artist: '가수',
                duration_seconds: 15,
            },
        ]
        vi.stubGlobal(
            'fetch',
            vi.fn(async (url: string) =>
                url === '/api/songs'
                    ? { ok: true, json: async () => songs }
                    : {
                          ok: true,
                          text: async () =>
                              '#EXTM3U\n#EXTINF:5.5,\nsegment0.ts\n#EXTINF:7.25,\nsegment1.ts\n#EXTINF:2.25,\nsegment2.ts\n',
                      }
            )
        )
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)
        const rows = document.querySelectorAll<HTMLButtonElement>('.song-row')
        const audio = document.querySelector('audio')!
        const next = document.querySelector<HTMLButtonElement>('#player-next')!
        const previous =
            document.querySelector<HTMLButtonElement>('#player-previous')!
        rows[0]!.click()
        await vi.advanceTimersByTimeAsync(0)
        audio.currentTime = 2
        next.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.currentTime).toBe(5.5)
        next.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.currentTime).toBe(12.75)
        previous.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.currentTime).toBe(0)
        previous.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.getAttribute('src')).toContain('/two/')
        audio.currentTime = 13
        next.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.getAttribute('src')).toContain('/one/')
    })

    it('곡이 하나일 때 다음 세그먼트로 이동하고 마지막에는 처음으로 돌아간다', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(async (url: string) =>
                url === '/api/songs'
                    ? {
                          ok: true,
                          json: async () => [
                              {
                                  id: 'one',
                                  title: '곡',
                                  artist: '가수',
                                  duration_seconds: 15,
                              },
                          ],
                      }
                    : {
                          ok: true,
                          text: async () =>
                              '#EXTINF:5.5,\nsegment0.ts\n#EXTINF:7.25,\nsegment1.ts\n#EXTINF:2.25,\nsegment2.ts',
                      }
            )
        )
        await import('../src/songs')
        await vi.advanceTimersByTimeAsync(0)
        document.querySelector<HTMLButtonElement>('.song-row')!.click()
        const audio = document.querySelector('audio')!
        const pause = vi.spyOn(audio, 'pause').mockImplementation(() => {})
        const next = document.getElementById('player-next')!
        audio.currentTime = 2
        next.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.currentTime).toBe(5.5)
        next.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.currentTime).toBe(12.75)
        next.click()
        await vi.advanceTimersByTimeAsync(0)
        expect(audio.currentTime).toBe(0)
        audio.currentTime = 10
        document.getElementById('player-previous')!.click()
        expect(audio.currentTime).toBe(0)
        expect(pause).not.toHaveBeenCalled()
        expect(HTMLMediaElement.prototype.play).toHaveBeenCalledOnce()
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
