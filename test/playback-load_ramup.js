import http from 'k6/http';
import { check, sleep } from 'k6';

const config = JSON.parse(open('./playback-config.json'));
const vus = Number(__ENV.VUS || config.vus);
const duration = __ENV.DURATION || config.duration;
const rampUp = __ENV.RAMP_UP || config.rampUp;
export const options = {
  stages: [
    { duration: rampUp, target: vus },
    { duration, target: vus },
  ],
  discardResponseBodies: true,
};

const baseURL = __ENV.BASE_URL || config.baseURL;
const songID = __ENV.SONG_ID || config.songID;
let pageLoaded = false;

// 홈페이지와 곡 목록을 불러온 후 설정된 곡의 세그먼트를 요청한다.
export default function () {
  if (!pageLoaded) {
    const page = http.get(`${baseURL}/`, { tags: { name: 'homepage' } });
    if (!check(page, { 'homepage status is 200': (response) => response.status === 200 })) {
      sleep(1);
      return;
    }

    const songs = http.get(`${baseURL}/api/songs`, { tags: { name: 'songs' } });
    if (!check(songs, { 'songs status is 200': (response) => response.status === 200 })) {
      sleep(1);
      return;
    }
    pageLoaded = true;
  }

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
