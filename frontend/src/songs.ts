interface Song {
    id: string
    title: string
    artist: string
    status: string
}

const player = document.querySelector<HTMLAudioElement>('#audio-player')!
const playbackStatus = document.querySelector<HTMLElement>('#playback-status')!
let selectedSongId = ''
let displayedSongs = ''
player.addEventListener('error', () => {
    playbackStatus.textContent = '음원을 재생할 수 없습니다.'
})

// 저장된 곡 목록을 표시하고 준비된 곡을 재생한다.
async function showSongs(): Promise<void> {
    const container = document.querySelector<HTMLElement>('.song-list')!
    try {
        const response = await fetch('/api/songs')
        if (!response.ok) throw new Error('Unable to load songs')
        const songs: Song[] = await response.json()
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
            button.addEventListener('click', () => {
                selectedSongId = song.id
                container.querySelectorAll('.song-row').forEach((row) => {
                    row.classList.toggle('is-selected', row === button)
                })
                playbackStatus.textContent = `${song.title} — ${song.artist}`
                player.src = `/api/songs/${encodeURIComponent(song.id)}/audio`
                void player
                    .play()
                    .then(() => {
                        player
                            .closest<HTMLElement>('.player')
                            ?.removeAttribute('hidden')
                    })
                    .catch(() => {
                        playbackStatus.textContent =
                            '음원을 재생할 수 없습니다.'
                    })
            })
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
