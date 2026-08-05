'use client';

import { useState } from 'react';

import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import Stack from '@mui/material/Stack';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import CircularProgress from '@mui/material/CircularProgress';

import { api } from 'src/lib/mpp-api';

// ----------------------------------------------------------------------

export function KioskView() {
  const [token, setToken] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [successData, setSuccessData] = useState<any>(null);

  const handleCheckIn = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token.trim()) return;

    setIsLoading(true);
    setErrorMsg('');
    setSuccessData(null);

    try {
      const response: any = await api
        .post('kiosk/checkin', {
          json: { qr_token: token.trim() },
        })
        .json();

      if (response.data) {
        setSuccessData(response.data);
      }
    } catch (err: any) {
      if (err.response) {
        const errData: any = await err.response.json().catch(() => ({}));
        setErrorMsg(errData.message || 'Check-in gagal, silakan coba lagi.');
      } else {
        setErrorMsg('Terjadi kesalahan jaringan.');
      }
    } finally {
      setIsLoading(false);
      setToken('');
    }
  };

  const handleReset = () => {
    setSuccessData(null);
    setToken('');
  };

  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        bgcolor: 'background.default',
        p: 2,
      }}
    >
      <Card sx={{ p: 5, width: 1, maxWidth: 600, textAlign: 'center', boxShadow: 3 }}>
        <Typography variant="h3" sx={{ mb: 2 }}>
          Kiosk Check-in MPP
        </Typography>

        {successData ? (
          <Stack spacing={4} alignItems="center">
            <Alert severity="success" sx={{ width: 1 }}>
              Check-in Berhasil!
            </Alert>
            <Box sx={{ p: 4, border: '2px dashed', borderColor: 'divider', borderRadius: 2 }}>
              <Typography variant="subtitle1" sx={{ color: 'text.secondary' }}>
                Nomor Antrean Anda
              </Typography>
              <Typography variant="h1" sx={{ color: 'primary.main', fontSize: '6rem !important' }}>
                {successData.nomor_antrian || 'A-000'}
              </Typography>
              <Typography variant="body2" sx={{ mt: 1, color: 'text.disabled' }}>
                Mohon tunggu hingga nomor Anda dipanggil.
              </Typography>
            </Box>
            <Button size="large" variant="contained" onClick={handleReset} sx={{ minWidth: 200 }}>
              Selesai
            </Button>
          </Stack>
        ) : (
          <form onSubmit={handleCheckIn}>
            <Stack spacing={3}>
              <Typography variant="body1" sx={{ color: 'text.secondary' }}>
                Silakan scan QR Code Anda atau masukkan Token Pendaftaran secara manual.
              </Typography>

              {errorMsg && <Alert severity="error">{errorMsg}</Alert>}

              <TextField
                fullWidth
                autoFocus
                size="large"
                label="Token Pendaftaran"
                placeholder="Misal: b4c2..."
                value={token}
                onChange={(e) => setToken(e.target.value)}
                disabled={isLoading}
              />

              <Button
                fullWidth
                size="large"
                type="submit"
                variant="contained"
                disabled={isLoading || !token.trim()}
                sx={{ height: 56 }}
              >
                {isLoading ? <CircularProgress size={24} color="inherit" /> : 'Check-in Sekarang'}
              </Button>
            </Stack>
          </form>
        )}
      </Card>
    </Box>
  );
}
