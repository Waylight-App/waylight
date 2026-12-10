/** Edge length of a stored icon: twice the size it is shown at, for sharp screens. */
const ICON_SIZE = 64;

/**
 * Scales an image file to a square PNG, so any photo or logo fits the size
 * limit of stored icons.
 *
 * @throws when the browser cannot decode the file
 */
export async function scaleIcon(file: Blob): Promise<Blob> {
  const image = await createImageBitmap(file);
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = ICON_SIZE;
  const scale = Math.min(ICON_SIZE / image.width, ICON_SIZE / image.height);
  const width = image.width * scale;
  const height = image.height * scale;
  canvas.getContext('2d')?.drawImage(image, (ICON_SIZE - width) / 2, (ICON_SIZE - height) / 2, width, height);
  image.close();
  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('empty canvas'))), 'image/png'),
  );
}
