import { mkdir, writeFile, readFile, unlink } from "node:fs/promises";
import { existsSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { S3Client, PutObjectCommand, GetObjectCommand, DeleteObjectCommand } from "@aws-sdk/client-s3";
import { config, r2Configured } from "./config.js";

function localDir(): string {
  if (process.env.FLOW_LOCAL_FILES_DIR) return resolve(process.env.FLOW_LOCAL_FILES_DIR);
  const here = dirname(fileURLToPath(import.meta.url));
  // dist/storage.js lives in apps/agent/dist ; src is run from dist after build.
  // apps/agent/data/files = two levels up from dist, then data/files.
  const fromDist = resolve(here, "..", "..", "data", "files");
  const fromSrc = resolve(here, "..", "data", "files");
  const cwdGuess = resolve(process.cwd(), "data", "files");
  for (const c of [fromDist, fromSrc, cwdGuess]) if (existsSync(c)) return c;
  return fromDist;
}

let s3: S3Client | null = null;
function getS3(): S3Client {
  if (!s3) {
    s3 = new S3Client({
      region: "auto",
      endpoint: `https://${config.r2.accountId}.r2.cloudflarestorage.com`,
      credentials: { accessKeyId: config.r2.accessKeyId, secretAccessKey: config.r2.secretAccessKey },
      forcePathStyle: false,
    });
  }
  return s3;
}

export type StoredFile = { key: string; storage: "r2" | "local" };

export async function putFile(tenantId: string, userId: string, fileId: string, name: string, mime: string, buf: Buffer): Promise<StoredFile> {
  const safeName = name.replace(/[^\w.\-]+/g, "_").slice(0, 120) || "file";
  const key = `${tenantId}/${userId}/${fileId}/${safeName}`;
  if (r2Configured()) {
    await getS3().send(new PutObjectCommand({ Bucket: config.r2.bucket, Key: key, Body: buf, ContentType: mime || "application/octet-stream" }));
    return { key, storage: "r2" };
  }
  const dir = localDir();
  await mkdir(dir, { recursive: true });
  const filePath = join(dir, `${fileId}-${safeName}`);
  await writeFile(filePath, buf);
  return { key: fileId, storage: "local" };
}

export async function getFileBytes(row: { storage: string; storage_key: string; name: string }): Promise<Buffer> {
  if (row.storage === "r2") {
    const res = await getS3().send(new GetObjectCommand({ Bucket: config.r2.bucket, Key: row.storage_key }));
    const bytes = await res.Body!.transformToByteArray();
    return Buffer.from(bytes);
  }
  const dir = localDir();
  const safeName = row.name.replace(/[^\w.\-]+/g, "_").slice(0, 120) || "file";
  return readFile(join(dir, `${row.storage_key}-${safeName}`));
}

export async function deleteFileBytes(row: { storage: string; storage_key: string; name: string }): Promise<void> {
  try {
    if (row.storage === "r2") {
      await getS3().send(new DeleteObjectCommand({ Bucket: config.r2.bucket, Key: row.storage_key }));
      return;
    }
    const dir = localDir();
    const safeName = row.name.replace(/[^\w.\-]+/g, "_").slice(0, 120) || "file";
    await unlink(join(dir, `${row.storage_key}-${safeName}`)).catch(() => {});
  } catch { /* best effort: the chat row is already deleted */ }
}

export function storageBackend(): "r2" | "local" {
  return r2Configured() ? "r2" : "local";
}
