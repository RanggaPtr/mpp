import ky from 'ky';

export const api = ky.create({
  prefixUrl: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8000/mpp/v1',
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 10000,
});
