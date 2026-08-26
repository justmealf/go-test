import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8080/api/v1',
  withCredentials: true, // Wajib agar HttpOnly Cookie terkirim
});

// Helper mendapatkan CSRF token dari Cookie
function getCookie(name) {
  const value = `; ${document.cookie}`;
  const parts = value.split(`; ${name}=`);
  if (parts.length === 2) return parts.pop().split(';').shift();
}

// Request Interceptor: Otomatis pasang Header CSRF Token
api.interceptors.request.use((config) => {
  const csrfToken = getCookie('XSRF-TOKEN');
  if (csrfToken) {
    config.headers['X-XSRF-TOKEN'] = csrfToken;
  }
  return config;
}, (error) => Promise.reject(error));

// Response Interceptor: Centralized Error Handling
api.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const status = error.response ? error.response.status : null;

    switch (status) {
      case 401:
        // Expired auth / session habis
        window.location.href = '/login?session=expired';
        break;
      case 403:
        // Permission Error / CSRF Failed
        alert('Akses Ditolak: Anda tidak memiliki izin untuk tindakan ini.');
        break;
      case 422:
        // Form Validation Error
        console.warn('Validation Failed:', error.response.data.error);
        break;
      case 429:
        // Rate Limit Feedback
        alert('Terlalu banyak permintaan. Silakan tunggu beberapa saat.');
        break;
      case 500:
      default:
        // Generic Server Error
        alert('Terjadi kesalahan pada server. Silakan coba lagi nanti.');
        break;
    }

    return Promise.reject(error);
  }
);

export default api;