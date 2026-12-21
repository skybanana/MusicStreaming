import type HlsType from 'hls.js'

declare const Hls: typeof HlsType

interface Song {
    id: string
    title: string
    artist: string
    status: string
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
const savedVolume = localStorage.getItem('player-volume')
if (savedVolume !== null) volume.value = savedVolume
player.volume = Number(volume.value)
player.addEventListener('error', () => {
    playbackStatus.textContent = '음원을 재생할 수 없습니다.'
})

// 선택한 곡의 HLS 스트림을 연결하고 재생한다.
function playSong(song: Song): void {
    selectedSongId = song.id
    document.querySelectorAll<HTMLElement>('.song-row').forEach((row) => {
        row.classList.toggle('is-selected', row.dataset.songId === song.id)
    })
    title.textContent = song.title
    artist.textContent = song.artist
    playbackStatus.textContent = ''
    document.querySelector<HTMLElement>('.player')!.hidden = false
    hls?.destroy()
    hls = undefined
    const source = `/api/songs/${encodeURIComponent(song.id)}/hls/index.m3u8`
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
    const next =
        shuffle.getAttribute('aria-pressed') === 'true'
            ? Math.floor(Math.random() * readySongs.length)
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
})
player.addEventListener('pause', () => {
    toggle.classList.add('is-paused')
    toggle.setAttribute('aria-label', '재생')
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
    .addEventListener('click', () => moveSong(-1))
document
    .querySelector<HTMLButtonElement>('#player-next')!
    .addEventListener('click', () => moveSong(1))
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

// 저장된 곡 목록을 표시하고 준비된 곡을 재생한다.
async function showSongs(): Promise<void> {
    const container = document.querySelector<HTMLElement>('.song-list')!
    try {
        const response = await fetch('/api/songs')
        if (!response.ok) throw new Error('Unable to load songs')
        const songs: Song[] = await response.json()
        readySongs = songs.filter((song) => song.status === 'READY')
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
            button.disabled = song.status !== 'READY'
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
            const songStatus = document.createElement('span')
            songStatus.className = 'song-status'
            songStatus.textContent = song.status
            button.addEventListener('click', () => playSong(song))
            button.append(cover, details, songStatus)
            container.append(button)
        }
    } catch {
        displayedSongs = ''
        container.textContent = '곡 목록을 불러올 수 없습니다.'
    }
}

void showSongs()
setInterval(() => void showSongs(), 3000)
