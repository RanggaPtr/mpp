'use client';

import { useState, useEffect } from 'react';

import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import Grid from '@mui/material/Grid';
import Alert from '@mui/material/Alert';
import Typography from '@mui/material/Typography';

import { api } from 'src/lib/mpp-api';

// ----------------------------------------------------------------------

export function DisplayView() {
  const [activeCalls, setActiveCalls] = useState<any[]>([]);
  const [errorMsg, setErrorMsg] = useState('');

  // Polling every 3 seconds
  useEffect(() => {
    const fetchCalls = async () => {
      try {
        const res: any = await api.get('loket/active-calls').json();
        if (res.data) {
          // Compare to trigger sound if new call? For simplicity, we just update state
          setActiveCalls(res.data);
          setErrorMsg('');
        }
      } catch (err) {
        console.error('Failed to fetch active calls', err);
        setErrorMsg('Gagal terhubung ke server');
      }
    };

    fetchCalls();
    const interval = setInterval(fetchCalls, 3000);
    return () => clearInterval(interval);
  }, []);

  const latestCall = activeCalls.length > 0 ? activeCalls[0] : null;
  const historyCalls = activeCalls.slice(1, 5);

  return (
    <Box sx={{ minHeight: '100vh', bgcolor: 'background.default', p: 4 }}>
      <Box sx={{ mb: 6, textAlign: 'center' }}>
        <Typography variant="h2" sx={{ fontWeight: 'bold' }}>
          MALL PELAYANAN PUBLIK
        </Typography>
        <Typography variant="h5" sx={{ color: 'text.secondary' }}>
          Daftar Antrean Saat Ini
        </Typography>
      </Box>

      {errorMsg && (
        <Alert severity="error" sx={{ mb: 4, mx: 'auto', maxWidth: 600 }}>
          {errorMsg}
        </Alert>
      )}

      <Grid container spacing={4}>
        {/* Main Display (Latest Called) */}
        <Grid item xs={12} md={8}>
          <Card
            sx={{
              p: 6,
              height: 1,
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              bgcolor: 'primary.dark',
              color: 'primary.contrastText',
              boxShadow: 10,
            }}
          >
            {latestCall ? (
              <>
                <Typography variant="h3" sx={{ mb: 2, opacity: 0.8 }}>
                  NOMOR ANTREAN
                </Typography>
                <Typography
                  variant="h1"
                  sx={{ fontSize: '10rem !important', fontWeight: 'bold', mb: 2 }}
                >
                  {latestCall.nomor}
                </Typography>
                <Typography variant="h2" sx={{ mt: 4, color: 'warning.main' }}>
                  SILAKAN MENUJU LOKET:
                </Typography>
                <Typography variant="h2" sx={{ mt: 1 }}>
                  {latestCall.loket_name}
                </Typography>
              </>
            ) : (
              <Typography variant="h3" sx={{ opacity: 0.6 }}>
                BELUM ADA PANGGILAN
              </Typography>
            )}
          </Card>
        </Grid>

        {/* History Display (Recent 4 Calls) */}
        <Grid item xs={12} md={4}>
          <Card sx={{ p: 4, height: 1, boxShadow: 4, bgcolor: 'background.paper' }}>
            <Typography
              variant="h5"
              sx={{
                mb: 4,
                fontWeight: 'bold',
                textAlign: 'center',
                borderBottom: '2px solid',
                pb: 2,
                borderColor: 'divider',
              }}
            >
              PANGGILAN SEBELUMNYA
            </Typography>

            {historyCalls.length > 0 ? (
              <Grid container spacing={3}>
                {historyCalls.map((call) => (
                  <Grid item xs={12} key={call.antrian_id}>
                    <Box
                      sx={{
                        p: 3,
                        borderRadius: 2,
                        bgcolor: 'background.neutral',
                        textAlign: 'center',
                      }}
                    >
                      <Typography variant="h3" sx={{ color: 'primary.main', mb: 1 }}>
                        {call.nomor}
                      </Typography>
                      <Typography variant="subtitle1" sx={{ color: 'text.secondary' }}>
                        {call.loket_name}
                      </Typography>
                    </Box>
                  </Grid>
                ))}
              </Grid>
            ) : (
              <Typography
                variant="body1"
                sx={{ color: 'text.disabled', textAlign: 'center', mt: 4 }}
              >
                Belum ada riwayat panggilan
              </Typography>
            )}
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
}
