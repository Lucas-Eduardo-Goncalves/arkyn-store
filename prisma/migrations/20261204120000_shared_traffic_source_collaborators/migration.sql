-- AlterTable
ALTER TABLE "SharedTrafficSource" ADD COLUMN     "sharedWithEmail" TEXT,
ADD COLUMN     "sharedWithName" TEXT;

-- CreateIndex
CREATE INDEX "SharedTrafficSource_trafficSourceId_createdAt_idx" ON "SharedTrafficSource"("trafficSourceId", "createdAt");

