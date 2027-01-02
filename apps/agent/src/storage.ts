import { mkdir, writeFile, readFile, unlink } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import {
  S3Client,
  PutObjectCommand,
  GetObjectCommand,
  DeleteObjectCommand,
} from "@aws-sdk/client-s3";
import { getSignedUrl } from "@aws-sdk/s3-request-presigner";
import { config, r2Configured } from "./config.js";

function localDir(): string {
  if (process.env.XEEM_LOCAL_FILES_DIR) return resolve(process.env.XEEM_LOCAL_FILES_DIR);
  const here = dirname(fileURLToPath(import.meta.url));
  // apps/agent/data/files resolves one level up from both src/ and dist/.
  return resolve(here, "..", "data", "files");
}

let s3: S3Client | null = null;
function getS3(): S3Client {
  if (!s3) {
    s3 = new S3Client({
      region: "auto",
      endpoint: `https://${config.r2.accountId}.r2.cloudflarestorage.com`,
      credentials: {
        accessKeyId: config.r2.accessKeyId,
        secretAccessKey: config.r2.secretAccessKey,
      },
      forcePathStyle: false,
    });
  }
  return s3;
}

export type StoredFile = { key: string; storage: "r2" | "local" };

// objectKey is the tenant-scoped R2 key for one file. Pure.
export function objectKey(tenantId: string, userId: string, fileId: string, name: string): string {
  const safeName = name.replace(/[^\w.-]+/g, "_").slice(0, 120) || "file";
  return `${tenantId}/${userId}/${fileId}/${safeName}`;
}

// keyBelongsTo checks that a key from a client is inside this tenant's, user's
// and file's prefix. Pure: stops one upload claiming another file's key.
export function keyBelongsTo(
  key: string,
  tenantId: string,
  userId: string,
  fileId: string,
): boolean {
  const prefix = `${tenantId}/${userId}/${fileId}/`;
  return key.startsWith(prefix) && key.length > prefix.length && !key.includes("..");
}

// signedPutUrl gives a short-lived URL (default 5 minutes) to upload one file
// straight to R2. Returns null when R2 is not configured (local mode keeps
// the normal multipart upload).
export async function signedPutUrl(
  tenantId: string,
  userId: string,
  fileId: string,
  name: string,
  mime: string,
  expiresSeconds = 300,
): Promise<{ url: string; key: string; expires_in: number } | null> {
  if (!r2Configured()) return null;
  const key = objectKey(tenantId, userId, fileId, name);
  const cmd = new PutObjectCommand({
    Bucket: config.r2.bucket,
    Key: key,
    ContentType: mime || "application/octet-stream",
  });
  const url = await getSignedUrl(getS3() as any, cmd as any, {
    expiresIn: Math.max(30, Math.min(expiresSeconds, 900)),
  });
  return { url, key, expires_in: expiresSeconds };
}

// signedGetUrl gives a short-lived download URL for one stored R2 object.
export async function signedGetUrl(
  row: { storage: string; storage_key: string; name: string },
  expiresSeconds = 300,
): Promise<string | null> {
  if (row.storage !== "r2" || !r2Configured()) return null;
  const cmd = new GetObjectCommand({ Bucket: config.r2.bucket, Key: row.storage_key });
  return getSignedUrl(getS3() as any, cmd as any, {
    expiresIn: Math.max(30, Math.min(expiresSeconds, 900)),
  });
}

// getR2Object reads one object by key (used to check and scan a direct upload).
export async function getR2Object(key: string): Promise<Buffer> {
  const res = await getS3().send(new GetObjectCommand({ Bucket: config.r2.bucket, Key: key }));
  const bytes = await res.Body!.transformToByteArray();
  return Buffer.from(bytes);
}

export async function putFile(
  tenantId: string,
  userId: string,
  fileId: string,
  name: string,
  mime: string,
  buf: Buffer,
): Promise<StoredFile> {
  const safeName = name.replace(/[^\w.-]+/g, "_").slice(0, 120) || "file";
  // Keys are tenant-scoped: <tenant>/<user>/<file-id>/<name>.
  const key = `${tenantId}/${userId}/${fileId}/${safeName}`;
  if (!r2Configured() && process.env.ENV === "production") {
    throw new Error("R2 storage is required in production");
  }
  if (r2Configured()) {
    await getS3().send(
      new PutObjectCommand({
        Bucket: config.r2.bucket,
        Key: key,
        Body: buf,
        ContentType: mime || "application/octet-stream",
      }),
    );
    return { key, storage: "r2" };
  }
  const dir = localDir();
  await mkdir(dir, { recursive: true });
  const filePath = join(dir, `${fileId}-${safeName}`);
  await writeFile(filePath, buf);
  return { key: fileId, storage: "local" };
}

export async function getFileBytes(row: {
  storage: string;
  storage_key: string;
  name: string;
}): Promise<Buffer> {
  if (row.storage === "r2") {
    const res = await getS3().send(
      new GetObjectCommand({ Bucket: config.r2.bucket, Key: row.storage_key }),
    );
    const bytes = await res.Body!.transformToByteArray();
    return Buffer.from(bytes);
  }
  const dir = localDir();
  const safeName = row.name.replace(/[^\w.-]+/g, "_").slice(0, 120) || "file";
  return readFile(join(dir, `${row.storage_key}-${safeName}`));
}

export async function deleteFileBytes(row: {
  storage: string;
  storage_key: string;
  name: string;
}): Promise<void> {
  try {
    if (row.storage === "r2") {
      await getS3().send(
        new DeleteObjectCommand({ Bucket: config.r2.bucket, Key: row.storage_key }),
      );
      return;
    }
    const dir = localDir();
    const safeName = row.name.replace(/[^\w.-]+/g, "_").slice(0, 120) || "file";
    await unlink(join(dir, `${row.storage_key}-${safeName}`)).catch(() => {});
  } catch {
    /* best effort: the chat row is already deleted */
  }
}

export function storageBackend(): "r2" | "local" {
  return r2Configured() ? "r2" : "local";
}
