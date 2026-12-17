// Offline rendering only. This module never issues or authenticates a QR.
import QRCode from '../../classroom/host/qr-vendor/index.mjs';
import Level from '../../classroom/host/qr-vendor/QRErrorCorrectLevel.mjs';

export const prefix = 'hoja:teacher-enroll:v1:';
export function teacherQRMatrix(payload) {
  if (typeof payload !== 'string' || payload.length !== prefix.length + 64 ||
      !payload.startsWith(prefix) || !/^[0-9a-f]{64}$/.test(payload.slice(prefix.length))) {
    throw new Error('Invalid teacher QR');
  }
  const qr = new QRCode(-1, Level.M);
  qr.addData(payload);
  qr.make();
  const n = qr.getModuleCount();
  return Array.from({length:n}, (_, row) =>
    Array.from({length:n}, (_, col) => qr.isDark(row,col) ? '1' : '0').join(''));
}
