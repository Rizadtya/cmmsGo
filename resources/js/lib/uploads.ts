export const maxPhotoBytes = 2 * 1024 * 1024;

// Vercel accepts request bodies up to 4.5 MB. Keep multipart photo content at
// or below 4 MB so field names, boundaries, and form data still fit.
export const maxPhotoRequestBytes = 4 * 1024 * 1024;

export const photoTooLargeMessage = 'Setiap foto maksimal 2 MB.';
export const photoRequestTooLargeMessage = 'Total foto dalam satu unggahan maksimal 4 MB.';

export function photoUploadError(files: File[]): string | null {
    if (files.some((file) => file.size > maxPhotoBytes)) {
        return photoTooLargeMessage;
    }
    if (files.reduce((total, file) => total + file.size, 0) > maxPhotoRequestBytes) {
        return photoRequestTooLargeMessage;
    }
    return null;
}
