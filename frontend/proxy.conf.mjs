export default {
  '/developers': {
    target: process.env.API_URL ?? 'http://localhost:8080',
    changeOrigin: true,
  },
};