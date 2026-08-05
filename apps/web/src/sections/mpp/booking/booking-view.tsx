'use client';

import dayjs from 'dayjs';
import QRCode from 'react-qr-code';
import { useState, useEffect } from 'react';

import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import Stack from '@mui/material/Stack';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import MenuItem from '@mui/material/MenuItem';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import CircularProgress from '@mui/material/CircularProgress';

import { api } from 'src/lib/api';

// ----------------------------------------------------------------------

export function BookingView() {
  const [instansis, setInstansis] = useState<any[]>([]);
  const [layanans, setLayanans] = useState<any[]>([]);

  const [formData, setFormData] = useState({
    instansi_id: '',
    jenis_layanan_id: '',
    tanggal: dayjs().format('YYYY-MM-DD'),
    name: '',
    phone: '',
    email: '',
  });

  const [isLoading, setIsLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [successData, setSuccessData] = useState<any>(null);
  const [qrTokenData, setQrTokenData] = useState<any>(null);

  // Load Instansi on mount
  useEffect(() => {
    const fetchInstansis = async () => {
      try {
        const res: any = await api.get('catalog/instansi').json();
        if (res.data) setInstansis(res.data);
      } catch (err) {
        console.error('Failed to load instansi', err);
      }
    };
    fetchInstansis();
  }, []);

  // Load Layanan when Instansi selected
  useEffect(() => {
    if (!formData.instansi_id) {
      setLayanans([]);
      return;
    }
    const fetchLayanans = async () => {
      try {
        const res: any = await api.get(`catalog/instansi/${formData.instansi_id}/layanan`).json();
        if (res.data) setLayanans(res.data);
      } catch (err) {
        console.error('Failed to load layanan', err);
      }
    };
    fetchLayanans();
  }, [formData.instansi_id]);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setErrorMsg('');
    setSuccessData(null);
    setQrTokenData(null);

    try {
      // 1. Create Booking
      const bookingRes: any = await api
        .post('booking', {
          json: formData,
        })
        .json();

      const booking = bookingRes.data;
      setSuccessData(booking);

      // 2. Generate QR
      if (booking?.id) {
        const qrRes: any = await api.post(`booking/${booking.id}/qr`).json();
        setQrTokenData(qrRes.data);
      }
    } catch (err: any) {
      if (err.response) {
        const errData: any = await err.response.json().catch(() => ({}));
        setErrorMsg(errData.message || 'Pendaftaran gagal.');
      } else {
        setErrorMsg('Terjadi kesalahan jaringan.');
      }
    } finally {
      setIsLoading(false);
    }
  };

  if (successData && qrTokenData) {
    return (
      <Box sx={{ py: 10, display: 'flex', justifyContent: 'center' }}>
        <Card sx={{ p: 5, maxWidth: 600, width: 1, textAlign: 'center', boxShadow: 3 }}>
          <Alert severity="success" sx={{ mb: 4, justifyContent: 'center' }}>
            Pendaftaran Berhasil!
          </Alert>

          <Typography variant="h4" sx={{ mb: 1 }}>
            {successData.instansi_name}
          </Typography>
          <Typography variant="subtitle1" sx={{ color: 'text.secondary', mb: 4 }}>
            {successData.layanan_name} - {successData.tanggal}
          </Typography>

          <Box sx={{ display: 'flex', justifyContent: 'center', mb: 3 }}>
            <Box sx={{ p: 2, bgcolor: 'common.white', borderRadius: 2 }}>
              <QRCode value={qrTokenData.qr_token} size={256} />
            </Box>
          </Box>

          <Typography variant="h6" sx={{ mb: 1, letterSpacing: 2 }}>
            TOKEN: {qrTokenData.qr_token}
          </Typography>

          <Typography variant="body2" sx={{ color: 'text.secondary', mb: 4 }}>
            Gunakan QR Code atau Token ini pada mesin Kiosk di lokasi MPP untuk melakukan Check-in
            dan mendapatkan Nomor Antrean.
          </Typography>

          <Button
            size="large"
            variant="contained"
            onClick={() => {
              setSuccessData(null);
              setQrTokenData(null);
              setFormData({ ...formData, name: '', phone: '', email: '' });
            }}
          >
            Daftar Lagi
          </Button>
        </Card>
      </Box>
    );
  }

  return (
    <Box sx={{ py: 10, display: 'flex', justifyContent: 'center' }}>
      <Card sx={{ p: { xs: 3, md: 5 }, maxWidth: 800, width: 1, boxShadow: 3 }}>
        <Typography variant="h4" sx={{ mb: 4 }}>
          Formulir Pendaftaran Antrean MPP
        </Typography>

        {errorMsg && (
          <Alert severity="error" sx={{ mb: 3 }}>
            {errorMsg}
          </Alert>
        )}

        <form onSubmit={handleSubmit}>
          <Stack spacing={3}>
            <TextField
              select
              fullWidth
              label="Pilih Instansi"
              name="instansi_id"
              value={formData.instansi_id}
              onChange={handleChange}
              required
            >
              {instansis.map((inst) => (
                <MenuItem key={inst.id} value={inst.id}>
                  {inst.name}
                </MenuItem>
              ))}
            </TextField>

            <TextField
              select
              fullWidth
              label="Pilih Jenis Layanan"
              name="jenis_layanan_id"
              value={formData.jenis_layanan_id}
              onChange={handleChange}
              required
              disabled={!formData.instansi_id}
            >
              {layanans.map((lay) => (
                <MenuItem key={lay.id} value={lay.id}>
                  {lay.name}
                </MenuItem>
              ))}
            </TextField>

            <TextField
              type="date"
              fullWidth
              label="Tanggal Kunjungan"
              name="tanggal"
              value={formData.tanggal}
              onChange={handleChange}
              required
              InputLabelProps={{ shrink: true }}
            />

            <TextField
              fullWidth
              label="Nama Lengkap"
              name="name"
              value={formData.name}
              onChange={handleChange}
              required
            />

            <TextField
              fullWidth
              label="Nomor WhatsApp/HP"
              name="phone"
              value={formData.phone}
              onChange={handleChange}
              required
            />

            <TextField
              fullWidth
              type="email"
              label="Alamat Email (Opsional)"
              name="email"
              value={formData.email}
              onChange={handleChange}
            />

            <Button
              type="submit"
              size="large"
              variant="contained"
              disabled={isLoading}
              sx={{ height: 56 }}
            >
              {isLoading ? <CircularProgress size={24} color="inherit" /> : 'Kirim Pendaftaran'}
            </Button>
          </Stack>
        </form>
      </Card>
    </Box>
  );
}
