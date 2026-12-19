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
    try {
        const response = await fetch('/api/songs')
        if (!response.ok) throw new Error('Unable to load songs')
        const songs: Song[] = await response.json()
        container.textContent = songs.length ? '' : 'No songs yet.'
        for (const song of songs) {
            const row = document.createElement('p')
            const button = document.createElement('button')
            button.textContent = `${song.title} — ${song.artist} (${song.status})`
            button.disabled = song.status !== 'READY'
            button.addEventListener('click', () => {
                player.src = `/api/songs/${encodeURIComponent(song.id)}/audio`
                void player.play()
            })
            row.append(button)
            container.append(row)
        }
    } catch {
        container.textContent = 'Unable to load songs.'
    }
}

void showSongs()
