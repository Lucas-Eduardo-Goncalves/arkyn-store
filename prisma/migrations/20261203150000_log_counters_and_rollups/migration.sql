-- DropIndex
DROP INDEX "HttpTraffic_status_method_level_trafficUserId_trafficSource_idx";

-- CreateTable
CREATE TABLE "TrafficSourceStats" (
    "trafficSourceId" TEXT NOT NULL,
    "httpTrafficCount" BIGINT NOT NULL DEFAULT 0,
    "httpTrafficInfo" BIGINT NOT NULL DEFAULT 0,
    "httpTrafficWarning" BIGINT NOT NULL DEFAULT 0,
    "httpTrafficFatal" BIGINT NOT NULL DEFAULT 0,
    "httpTrafficElapsedSum" BIGINT NOT NULL DEFAULT 0,
    "coreLogCount" BIGINT NOT NULL DEFAULT 0,
    "coreLogInfo" BIGINT NOT NULL DEFAULT 0,
    "coreLogWarning" BIGINT NOT NULL DEFAULT 0,
    "coreLogFatal" BIGINT NOT NULL DEFAULT 0,
    "lastHttpTrafficAt" TIMESTAMP(3),
    "lastCoreLogAt" TIMESTAMP(3),
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "TrafficSourceStats_pkey" PRIMARY KEY ("trafficSourceId")
);

-- CreateTable
CREATE TABLE "HttpTrafficHourlyStats" (
    "trafficSourceId" TEXT NOT NULL,
    "bucket" TIMESTAMP(3) NOT NULL,
    "totalRequests" INTEGER NOT NULL DEFAULT 0,
    "clientErrors" INTEGER NOT NULL DEFAULT 0,
    "serverErrors" INTEGER NOT NULL DEFAULT 0,
    "fatalCount" INTEGER NOT NULL DEFAULT 0,
    "elapsedTimeSum" BIGINT NOT NULL DEFAULT 0,
    "elapsedTimeMax" INTEGER NOT NULL DEFAULT 0,
    "apdexSatisfied" INTEGER NOT NULL DEFAULT 0,
    "apdexTolerating" INTEGER NOT NULL DEFAULT 0,

    CONSTRAINT "HttpTrafficHourlyStats_pkey" PRIMARY KEY ("trafficSourceId","bucket")
);

-- CreateIndex
CREATE INDEX "Domain_value_idx" ON "Domain"("value");

-- CreateIndex
CREATE INDEX "Pathname_domainId_value_idx" ON "Pathname"("domainId", "value");

-- CreateIndex
CREATE INDEX "HttpTraffic_trafficSourceId_level_createdAt_idx" ON "HttpTraffic"("trafficSourceId", "level", "createdAt");

-- CreateIndex
CREATE INDEX "HttpTraffic_domainId_idx" ON "HttpTraffic"("domainId");

-- CreateIndex
CREATE INDEX "HttpTraffic_pathnameId_createdAt_idx" ON "HttpTraffic"("pathnameId", "createdAt");

-- CreateIndex
CREATE INDEX "CoreLog_trafficSourceId_createdAt_idx" ON "CoreLog"("trafficSourceId", "createdAt");

-- CreateIndex
CREATE INDEX "CoreLog_corePathnameId_idx" ON "CoreLog"("corePathnameId");

-- CreateIndex
CREATE INDEX "CorePathname_value_idx" ON "CorePathname"("value");

-- CreateIndex
CREATE INDEX "Exception_trafficSourceId_lastSeenAt_idx" ON "Exception"("trafficSourceId", "lastSeenAt");

-- CreateIndex
CREATE INDEX "ExceptionOccurrence_exceptionId_createdAt_idx" ON "ExceptionOccurrence"("exceptionId", "createdAt");

-- AddForeignKey
ALTER TABLE "TrafficSourceStats" ADD CONSTRAINT "TrafficSourceStats_trafficSourceId_fkey" FOREIGN KEY ("trafficSourceId") REFERENCES "TrafficSource"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "HttpTrafficHourlyStats" ADD CONSTRAINT "HttpTrafficHourlyStats_trafficSourceId_fkey" FOREIGN KEY ("trafficSourceId") REFERENCES "TrafficSource"("id") ON DELETE CASCADE ON UPDATE CASCADE;

