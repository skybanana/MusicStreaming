interface Song {
    id: string
    title: string
    artist: string
    status: string
}

// 저장된 곡 목록을 표시하고 준비된 곡을 재생한다.
async function showSongs(): Promise<void> {
    const container = document.querySelector<HTMLElement>('.songs')!
    const player = document.querySelector<HTMLAudioElement>('#audio-player')!
    const playbackStatus =
        document.querySelector<HTMLElement>('#playback-status')!
    player.addEventListener('error', () => {
        playbackStatus.textContent = '음원을 재생할 수 없습니다.'
    })
    try {
        const response = await fetch('/api/songs')
        if (!response.ok) throw new Error('Unable to load songs')
        const songs: Song[] = await response.json()
        container.textContent = songs.length ? '' : '등록된 곡이 없습니다.'
        for (const song of songs) {
            const row = document.createElement('p')
            const button = document.createElement('button')
            button.textContent = `${song.title} — ${song.artist} (${song.status})`
            button.disabled = song.status !== 'READY'
            button.addEventListener('click', () => {
                playbackStatus.textContent = `${song.title} — ${song.artist}`
                player.src = `/api/songs/${encodeURIComponent(song.id)}/audio`
                void player.play().catch(() => {
                    playbackStatus.textContent = '음원을 재생할 수 없습니다.'
                })
            })
            row.append(button)
            container.append(row)
        }
    } catch {
        container.textContent = '곡 목록을 불러올 수 없습니다.'
    }
}

void showSongs()
