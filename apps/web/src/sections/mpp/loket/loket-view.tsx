'use client';

import { useState } from 'react';

import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import Stack from '@mui/material/Stack';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Divider from '@mui/material/Divider';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import CircularProgress from '@mui/material/CircularProgress';

import { api } from 'src/lib/mpp-api';

// ----------------------------------------------------------------------

export function LoketView() {
  const [loketId, setLoketId] = useState('loket-1'); // Default loket id for testing
  const [currentSession, setCurrentSession] = useState<any>(null);

  const [isCalling, setIsCalling] = useState(false);
  const [isFinishing, setIsFinishing] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');

  const handleCallNext = async () => {
    setIsCalling(true);
    setErrorMsg('');

    try {
      const res: any = await api
        .post('loket/call', {
          json: { loket_id: loketId },
        })
        .json();

      if (res.data) {
        setCurrentSession(res.data);
      }
    } catch (err: any) {
      if (err.response) {
        const errData: any = await err.response.json().catch(() => ({}));
        setErrorMsg(errData.message || 'Gagal memanggil antrean. Mungkin antrean kosong.');
      } else {
        setErrorMsg('Terjadi kesalahan jaringan.');
      }
    } finally {
      setIsCalling(false);
    }
  };

  const handleFinish = async (outcome: string) => {
    if (!currentSession) return;

    setIsFinishing(true);
    setErrorMsg('');

    try {
      await api
        .post('loket/finish', {
          json: {
            session_id: currentSession.session_id,
            outcome,
          },
        })
        .json();

      setCurrentSession(null);
    } catch (err: any) {
      if (err.response) {
        const errData: any = await err.response.json().catch(() => ({}));
        setErrorMsg(errData.message || 'Gagal menyelesaikan sesi.');
      } else {
        setErrorMsg('Terjadi kesalahan jaringan.');
      }
    } finally {
      setIsFinishing(false);
    }
  };

  return (
    <Box sx={{ py: 5, px: 3, display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
      <Typography variant="h3" sx={{ mb: 4 }}>
        Dashboard Petugas Loket
      </Typography>

      <Card sx={{ p: 4, width: 1, maxWidth: 600, boxShadow: 3 }}>
        <Stack spacing={3}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
            <Typography variant="subtitle2">LOKET ID:</Typography>
            <TextField
              size="small"
              value={loketId}
              onChange={(e) => setLoketId(e.target.value)}
              disabled={!!currentSession}
              sx={{ width: 200 }}
            />
          </Box>

          <Divider />

          {errorMsg && <Alert severity="error">{errorMsg}</Alert>}

          <Box sx={{ textAlign: 'center', py: 4, bgcolor: 'background.neutral', borderRadius: 2 }}>
            <Typography variant="overline" sx={{ color: 'text.secondary' }}>
              Sedang Dilayani
            </Typography>

            {currentSession ? (
              <Box sx={{ mt: 2 }}>
                <Typography
                  variant="h1"
                  sx={{ color: 'primary.main', mb: 1, fontSize: '4rem !important' }}
                >
                  {currentSession.nomor}
                </Typography>
                <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                  Antrian ID: {currentSession.antrian_id}
                </Typography>
              </Box>
            ) : (
              <Typography variant="h4" sx={{ color: 'text.disabled', mt: 2 }}>
                - KOSONG -
              </Typography>
            )}
          </Box>

          {!currentSession ? (
            <Button
              size="large"
              variant="contained"
              color="primary"
              onClick={handleCallNext}
              disabled={isCalling || !loketId}
              sx={{ height: 64, fontSize: '1.25rem' }}
            >
              {isCalling ? <CircularProgress size={28} color="inherit" /> : 'PANGGIL SELANJUTNYA'}
            </Button>
          ) : (
            <Stack direction="row" spacing={2}>
              <Button
                fullWidth
                size="large"
                variant="outlined"
                color="warning"
                onClick={() => handleFinish('HOLD')}
                disabled={isFinishing}
              >
                HOLD
              </Button>
              <Button
                fullWidth
                size="large"
                variant="outlined"
                color="info"
                onClick={() => handleFinish('TRANSFERRED')}
                disabled={isFinishing}
              >
                TRANSFER
              </Button>
              <Button
                fullWidth
                size="large"
                variant="contained"
                color="success"
                onClick={() => handleFinish('DONE')}
                disabled={isFinishing}
              >
                {isFinishing ? <CircularProgress size={24} color="inherit" /> : 'SELESAI'}
              </Button>
            </Stack>
          )}
        </Stack>
      </Card>
    </Box>
  );
}
