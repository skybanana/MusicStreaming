import http from 'k6/http';
import { check, sleep } from 'k6';

const config = JSON.parse(open('./playback-config.json'));
const vus = Number(__ENV.VUS || config.vus);
const duration = __ENV.DURATION || config.duration;
export const options = {
  vus,
  duration,
  discardResponseBodies: true,
};

const baseURL = __ENV.BASE_URL || config.baseURL;
const songID = __ENV.SONG_ID || config.songID;

// 재생목록을 읽고 각 세그먼트를 재생 길이 간격으로 요청한다.
export default function () {
  const songURL = `${baseURL}/api/songs/${songID}/hls`;
  const playlist = http.get(`${songURL}/index.m3u8`, {
    responseType: 'text',
    tags: { name: 'playlist' },
  });

  if (!check(playlist, { 'playlist status is 200': (response) => response.status === 200 })) {
    sleep(1);
    return;
  }

  const lines = playlist.body.split(/\r?\n/);
  let duration = 0;
  for (const line of lines) {
    if (line.startsWith('#EXTINF:')) {
      duration = Number.parseFloat(line.slice(8));
    } else if (line && !line.startsWith('#')) {
      const segment = http.get(`${songURL}/${line}`, { tags: { name: 'segment' } });
      if (!check(segment, { 'segment status is 200': (response) => response.status === 200 })) {
        break;
      }
      sleep(duration);
    }
  }
}
