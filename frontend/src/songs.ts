import type HlsType from 'hls.js'

declare const Hls: typeof HlsType

interface Song {
    id: string
    title: string
    artist: string
    duration_seconds: number
}

const player = document.querySelector<HTMLAudioElement>('#audio-player')!
const playbackStatus = document.querySelector<HTMLElement>('#playback-status')!
const title = document.querySelector<HTMLElement>('#player-title')!
const artist = document.querySelector<HTMLElement>('#player-artist')!
const progress = document.querySelector<HTMLInputElement>('#player-progress')!
const volume = document.querySelector<HTMLInputElement>('#player-volume')!
const mute = document.querySelector<HTMLButtonElement>('#player-mute')!
const time = document.querySelector<HTMLElement>('#player-time')!
const toggle = document.querySelector<HTMLButtonElement>('#player-toggle')!
const shuffle = document.querySelector<HTMLButtonElement>('#player-shuffle')!
const repeat = document.querySelector<HTMLButtonElement>('#player-repeat')!
let hls: HlsType | undefined
let readySongs: Song[] = []
let selectedSongId = ''
let displayedSongs = ''
let pageCount = 1
let hasMore = true
let loadingSongs = false
let segmentStarts: Promise<number[]> = Promise.resolve([])
const savedVolume = localStorage.getItem('player-volume')
if (savedVolume !== null) volume.value = savedVolume
player.volume = Number(volume.value)
player.addEventListener('error', () => {
    playbackStatus.textContent = '음원을 재생할 수 없습니다.'
})

// 선택한 곡의 HLS 스트림을 연결하고 재생한다.
function playSong(song: Song): void {
    if (selectedSongId === song.id) {
        if (player.paused)
            void player.play().catch(() => {
                playbackStatus.textContent = '음원을 재생할 수 없습니다.'
            })
        else player.pause()
        return
    }
    selectedSongId = song.id
    document.querySelectorAll<HTMLElement>('.song-row').forEach((row) => {
        row.classList.toggle('is-selected', row.dataset.songId === song.id)
        row.classList.remove('is-playing')
    })
    title.textContent = song.title
    artist.textContent = song.artist
    playbackStatus.textContent = ''
    document.querySelector<HTMLElement>('.player')!.hidden = false
    hls?.destroy()
    hls = undefined
    const source = `/api/songs/${encodeURIComponent(song.id)}/hls/index.m3u8`
    segmentStarts = fetch(source)
        .then((response) => {
            if (!response.ok) throw new Error('Unable to load playlist')
            return response.text()
        })
        .then((playlist) => {
            const starts: number[] = []
            let elapsed = 0
            for (const line of playlist.split(/\r?\n/)) {
                if (line.startsWith('#EXTINF:')) {
                    starts.push(elapsed)
                    elapsed += Number.parseFloat(line.slice(8))
                }
            }
            return starts
        })
        .catch(() => [])
    if (player.canPlayType('application/vnd.apple.mpegurl')) {
        player.src = source
    } else if (Hls.isSupported()) {
        hls = new Hls()
        hls.on(Hls.Events.ERROR, (_event, data) => {
            if (data.fatal)
                playbackStatus.textContent = '음원을 재생할 수 없습니다.'
        })
        hls.loadSource(source)
        hls.attachMedia(player)
    } else {
        playbackStatus.textContent =
            '이 브라우저는 HLS 재생을 지원하지 않습니다.'
        return
    }
    void player.play().catch(() => {
        playbackStatus.textContent = '음원을 재생할 수 없습니다.'
    })
}

// 재생 시간을 분과 초로 표시한다.
function formatTime(seconds: number): string {
    const value = Number.isFinite(seconds) ? Math.floor(seconds) : 0
    return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`
}

// 목록의 이전 또는 다음 준비된 곡을 재생한다.
function moveSong(direction: number): void {
    const index = readySongs.findIndex((song) => song.id === selectedSongId)
    if (readySongs.length === 1) {
        player.currentTime = 0
        void player.play().catch(() => {
            playbackStatus.textContent = '음원을 재생할 수 없습니다.'
        })
        return
    }
    const next =
        shuffle.getAttribute('aria-pressed') === 'true'
            ? (index +
                  1 +
                  Math.floor(Math.random() * (readySongs.length - 1))) %
              readySongs.length
            : (index + direction + readySongs.length) % readySongs.length
    const song = readySongs[next]
    if (song) playSong(song)
}

toggle.addEventListener('click', () => {
    if (player.paused)
        void player.play().catch(() => {
            playbackStatus.textContent = '음원을 재생할 수 없습니다.'
        })
    else player.pause()
})
player.addEventListener('play', () => {
    toggle.classList.remove('is-paused')
    toggle.setAttribute('aria-label', '일시정지')
    document.querySelector('.song-row.is-selected')?.classList.add('is-playing')
})
player.addEventListener('pause', () => {
    toggle.classList.add('is-paused')
    toggle.setAttribute('aria-label', '재생')
    document
        .querySelector('.song-row.is-playing')
        ?.classList.remove('is-playing')
})
player.addEventListener('timeupdate', () => {
    progress.value = String(
        player.duration ? (player.currentTime / player.duration) * 1000 : 0
    )
    time.textContent = `${formatTime(player.currentTime)} / ${formatTime(player.duration)}`
})
progress.addEventListener('input', () => {
    if (Number.isFinite(player.duration))
        player.currentTime = (Number(progress.value) / 1000) * player.duration
})
volume.addEventListener('input', () => {
    player.volume = Number(volume.value)
    localStorage.setItem('player-volume', volume.value)
    player.muted = false
    mute.setAttribute('aria-pressed', 'false')
    mute.setAttribute('aria-label', '음소거')
})
mute.addEventListener('click', () => {
    player.muted = !player.muted
    mute.setAttribute('aria-pressed', String(player.muted))
    mute.setAttribute('aria-label', player.muted ? '음소거 해제' : '음소거')
})
document
    .querySelector<HTMLButtonElement>('#player-previous')!
    .addEventListener('click', async () => {
        if (readySongs.length === 1) {
            player.currentTime = 0
            return
        }
        const songId = selectedSongId
        const starts = await segmentStarts
        if (songId !== selectedSongId || starts.length === 0) return
        if (starts.length > 1 && player.currentTime >= starts[1]!)
            player.currentTime = 0
        else moveSong(-1)
    })
document
    .querySelector<HTMLButtonElement>('#player-next')!
    .addEventListener('click', async () => {
        const songId = selectedSongId
        const starts = await segmentStarts
        if (songId !== selectedSongId || starts.length === 0) return
        const next = starts.find((start) => start > player.currentTime)
        if (next !== undefined) player.currentTime = next
        else if (readySongs.length === 1) player.currentTime = 0
        else moveSong(1)
    })
shuffle.addEventListener('click', () => {
    shuffle.setAttribute(
        'aria-pressed',
        String(shuffle.getAttribute('aria-pressed') !== 'true')
    )
})
repeat.addEventListener('click', () => {
    player.loop = !player.loop
    repeat.setAttribute('aria-pressed', String(player.loop))
})
player.addEventListener('ended', () => moveSong(1))

// 저장된 곡 목록을 표시하고 선택한 곡을 재생한다.
async function showSongs(loadMore = false): Promise<void> {
    const container = document.querySelector<HTMLElement>('.song-list')!
    if (loadingSongs) return
    loadingSongs = true
    try {
        const response = await fetch(
            loadMore ? `/api/songs?offset=${pageCount * 10}` : '/api/songs'
        )
        if (!response.ok) throw new Error('Unable to load songs')
        const batch: Song[] = await response.json()
        if (loadMore) pageCount++
        if (loadMore || pageCount === 1) hasMore = batch.length === 10
        const songs = loadMore
            ? [...readySongs, ...batch]
            : [...batch, ...readySongs.slice(10)]
        readySongs = songs
        const serializedSongs = JSON.stringify(songs)
        if (serializedSongs === displayedSongs) return
        displayedSongs = serializedSongs
        container.textContent = songs.length ? '' : '등록된 곡이 없습니다.'
        for (const song of songs) {
            const button = document.createElement('button')
            button.type = 'button'
            button.className = 'song-row'
            button.dataset.songId = song.id
            button.classList.toggle('is-selected', song.id === selectedSongId)
            button.classList.toggle(
                'is-playing',
                song.id === selectedSongId && !player.paused
            )
            const cover = document.createElement('span')
            cover.className = 'song-cover'
            cover.setAttribute('aria-hidden', 'true')
            const details = document.createElement('span')
            details.className = 'song-details'
            const title = document.createElement('span')
            title.className = 'song-title'
            title.textContent = song.title
            const artist = document.createElement('span')
            artist.className = 'song-artist'
            artist.textContent = song.artist
            details.append(title, artist)
            const record = document.createElement('span')
            record.className = 'song-record'
            record.innerHTML = `
                <span class="song-metric" aria-hidden="true"><img src="assets/track-headphone.svg" alt=""><span>—</span></span>
                <span class="song-metric song-duration"><img src="assets/track-clock.svg" alt=""><span>—</span></span>
                <img src="assets/track-heart.svg" alt="">
                <img src="assets/track-more.svg" alt="">
            `
            record.querySelector('.song-duration span')!.textContent =
                formatTime(song.duration_seconds)
            button.addEventListener('click', () => playSong(song))
            button.append(cover, details, record)
            container.append(button)
        }
    } catch {
        displayedSongs = ''
        container.textContent = '곡 목록을 불러올 수 없습니다.'
    } finally {
        loadingSongs = false
    }
}

const mainContent = document.querySelector<HTMLElement>('.main-content')!
mainContent.addEventListener('scroll', () => {
    if (
        hasMore &&
        !loadingSongs &&
        mainContent.scrollTop + mainContent.clientHeight >=
            mainContent.scrollHeight - 1
    ) {
        void showSongs(true)
    }
})

void showSongs()
setInterval(() => void showSongs(), 3000)
