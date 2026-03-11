import { motion, AnimatePresence } from "framer-motion";
import { useTranslation } from "react-i18next";
import {
  X,
  TrendingUp,
  TrendingDown,
  ExternalLink,
  Clock,
  Activity,
  BarChart3,
  DollarSign,
} from "lucide-react";
import { useQuadrantStore } from "../store/quadrantStore";
import {
  getZoneColor,
  getZoneLabelKey,
  getZoneDescKey,
} from "../types/quadrant";
import { KlineChart } from "./KlineChart";
import { formatPrice, formatVolume, formatTimeAgo } from "../utils/format";
import { cn } from "../utils/cn";
import { useEffect } from "react";

export function DetailDrawer() {
  const { t } = useTranslation();
  const { drawerOpen, selectedPoint, closeDrawer } = useQuadrantStore();

  // Handle ESC key to close drawer
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && drawerOpen) {
        closeDrawer();
      }
    };

    if (drawerOpen) {
      document.addEventListener("keydown", handleKeyDown);
      // Prevent body scroll when drawer is open
      document.body.style.overflow = "hidden";

      return () => {
        document.removeEventListener("keydown", handleKeyDown);
        document.body.style.overflow = "";
      };
    }
  }, [drawerOpen, closeDrawer]);

  if (!selectedPoint) return null;

  const isLong = selectedPoint.score > 0;
  const zoneColor = getZoneColor(selectedPoint.zone);
  const isGolden =
    selectedPoint.zone === "GOLDEN_LONG" ||
    selectedPoint.zone === "GOLDEN_SHORT";

  // Get RSI zone text
  const getRsiZoneText = (rsi: number) => {
    if (rsi < 30) return t("drawer.rsiZones.oversold");
    if (rsi > 70) return t("drawer.rsiZones.overbought");
    return t("drawer.rsiZones.normal");
  };

  // Get signal strength text
  const getSignalStrengthText = (strength: number) => {
    if (strength >= 80) return t("drawer.signalStrength.strong");
    if (strength >= 50) return t("drawer.signalStrength.medium");
    return t("drawer.signalStrength.weak");
  };

  return (
    <AnimatePresence>
      {drawerOpen && (
        <>
          {/* Backdrop */}
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="fixed inset-0 z-40 bg-black/40 backdrop-blur-sm"
            onClick={closeDrawer}
          />

          {/* Drawer */}
          <motion.div
            initial={{ x: "100%" }}
            animate={{ x: 0 }}
            exit={{ x: "100%" }}
            transition={{ type: "spring", damping: 30, stiffness: 300 }}
            className="fixed right-0 top-0 bottom-0 z-50 w-full max-w-2xl bg-white shadow-2xl overflow-hidden flex flex-col"
          >
            {/* Header */}
            <div
              className="flex-shrink-0 relative overflow-hidden"
              style={{
                background: `linear-gradient(135deg, ${isLong ? "rgba(34, 197, 94, 0.1)" : "rgba(239, 68, 68, 0.1)"} 0%, rgba(255, 255, 255, 1) 100%)`,
              }}
            >
              {/* Decorative elements */}
              <div
                className="absolute -right-16 -top-16 w-48 h-48 rounded-full opacity-20"
                style={{ backgroundColor: zoneColor }}
              />
              <div
                className="absolute -right-8 top-20 w-32 h-32 rounded-full opacity-10"
                style={{ backgroundColor: zoneColor }}
              />

              <div className="relative px-6 py-5">
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-4">
                    {/* Symbol badge */}
                    <div className="flex flex-col">
                      <span className="text-3xl font-bold text-gray-900 tracking-tight">
                        {selectedPoint.symbol}
                      </span>
                      <div className="flex items-center gap-2 mt-1">
                        <span className="px-2.5 py-0.5 text-xs font-semibold rounded-full bg-gray-100 text-gray-600 border border-gray-200">
                          {selectedPoint.interval}
                        </span>
                        <div
                          className={cn(
                            "flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold",
                            isLong
                              ? "bg-green-100 text-green-700 border border-green-200"
                              : "bg-red-100 text-red-700 border border-red-200",
                          )}
                        >
                          {isLong ? (
                            <TrendingUp className="w-3.5 h-3.5" />
                          ) : (
                            <TrendingDown className="w-3.5 h-3.5" />
                          )}
                          {isLong
                            ? t("drawer.longSignal")
                            : t("drawer.shortSignal")}
                        </div>
                      </div>
                    </div>
                  </div>

                  <div className="flex items-center gap-4">
                    {/* Score */}
                    <div className="text-right">
                      <div
                        className="text-3xl font-bold tracking-tight"
                        style={{ color: zoneColor }}
                      >
                        {selectedPoint.score > 0 ? "+" : ""}
                        {selectedPoint.score}
                      </div>
                      <div className="text-xs text-gray-400 mt-0.5">
                        {t("drawer.signalScore")}
                      </div>
                    </div>
                    <button
                      onClick={closeDrawer}
                      className="p-2 rounded-xl hover:bg-gray-100 transition-colors group"
                    >
                      <X className="w-5 h-5 text-gray-400 group-hover:text-gray-600" />
                    </button>
                  </div>
                </div>

                {/* Zone info */}
                <div className="mt-4 flex items-center gap-3">
                  <span
                    className="px-3 py-1.5 rounded-lg text-sm font-semibold text-white shadow-sm"
                    style={{
                      backgroundColor: zoneColor,
                      boxShadow: isGolden
                        ? `0 4px 14px ${zoneColor}40`
                        : "none",
                    }}
                  >
                    {t(getZoneLabelKey(selectedPoint.zone))}
                  </span>
                  <span className="text-sm text-gray-500">
                    {t(getZoneDescKey(selectedPoint.zone))}
                  </span>
                </div>
              </div>
            </div>

            {/* Content */}
            <div className="flex-1 overflow-y-auto">
              {/* Price & Stats Section */}
              <div className="px-6 py-5 border-b border-gray-100">
                {/* Price card */}
                <div className="relative p-6 rounded-2xl bg-gradient-to-br from-gray-50 to-gray-100 border border-gray-200 overflow-hidden">
                  <div className="absolute top-0 right-0 w-32 h-32 bg-gradient-to-br from-white to-transparent rounded-bl-full" />
                  <div className="relative">
                    <div className="flex items-center gap-2 text-gray-500 mb-2">
                      <DollarSign className="w-4 h-4" />
                      <span className="text-sm font-medium">
                        {t("drawer.currentPrice")}
                      </span>
                    </div>
                    <div className="text-4xl font-bold text-gray-900 num tracking-tight">
                      ${formatPrice(selectedPoint.price)}
                    </div>
                    <div
                      className={cn(
                        "mt-2 inline-flex items-center gap-1 text-sm font-semibold px-2 py-0.5 rounded-md",
                        selectedPoint.change24h >= 0
                          ? "bg-green-50 text-green-600"
                          : "bg-red-50 text-red-600",
                      )}
                    >
                      {selectedPoint.change24h >= 0 ? (
                        <TrendingUp className="w-3.5 h-3.5" />
                      ) : (
                        <TrendingDown className="w-3.5 h-3.5" />
                      )}
                      24h {selectedPoint.change24h >= 0 ? "+" : ""}
                      {selectedPoint.change24h.toFixed(2)}%
                    </div>
                  </div>
                </div>

                {/* Stats grid */}
                <div className="grid grid-cols-3 gap-4 mt-4">
                  <div className="p-4 bg-white rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-shadow">
                    <div className="flex items-center gap-2 text-gray-400 mb-2">
                      <Activity className="w-4 h-4" />
                      <span className="text-xs font-medium">RSI</span>
                    </div>
                    <div
                      className={cn(
                        "text-2xl font-bold num",
                        selectedPoint.rsi < 30
                          ? "text-green-600"
                          : selectedPoint.rsi > 70
                            ? "text-red-600"
                            : "text-gray-900",
                      )}
                    >
                      {selectedPoint.rsi.toFixed(1)}
                    </div>
                    <div className="text-xs text-gray-400 mt-1">
                      {getRsiZoneText(selectedPoint.rsi)}
                    </div>
                  </div>

                  <div className="p-4 bg-white rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-shadow">
                    <div className="flex items-center gap-2 text-gray-400 mb-2">
                      <BarChart3 className="w-4 h-4" />
                      <span className="text-xs font-medium">
                        {t("drawer.divergenceStrength")}
                      </span>
                    </div>
                    <div className="text-2xl font-bold num text-gray-900">
                      {selectedPoint.divergenceStrength}
                    </div>
                    <div className="text-xs text-gray-400 mt-1">
                      {getSignalStrengthText(selectedPoint.divergenceStrength)}
                    </div>
                  </div>

                  <div className="p-4 bg-white rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-shadow">
                    <div className="flex items-center gap-2 text-gray-400 mb-2">
                      <BarChart3 className="w-4 h-4" />
                      <span className="text-xs font-medium">
                        {t("drawer.volume24h")}
                      </span>
                    </div>
                    <div className="text-2xl font-bold num text-gray-900">
                      ${formatVolume(selectedPoint.volume24h)}
                    </div>
                    <div className="text-xs text-gray-400 mt-1">
                      {t("drawer.volume")}
                    </div>
                  </div>
                </div>

                {/* Detection time */}
                <div className="flex items-center gap-2 text-sm text-gray-400 mt-4">
                  <Clock className="w-4 h-4" />
                  <span>
                    {t("drawer.detectedAt", {
                      time: formatTimeAgo(selectedPoint.detectedAt, t),
                    })}
                  </span>
                </div>
              </div>

              {/* Chart section */}
              <div className="p-6">
                <div className="flex items-center justify-between mb-4">
                  <h3 className="text-sm font-semibold text-gray-700 uppercase tracking-wide">
                    {t("drawer.chartTitle")}
                  </h3>
                  <span className="text-xs text-gray-400">
                    {t("drawer.dragHint")}
                  </span>
                </div>
                <div
                  className="bg-white rounded-2xl border border-gray-200 overflow-hidden shadow-sm"
                  style={{ height: "480px" }}
                >
                  <KlineChart point={selectedPoint} />
                </div>
              </div>

              {/* Action buttons */}
              <div className="px-6 pb-6">
                <a
                  href={`https://www.binance.com/zh-CN/futures/${selectedPoint.symbol}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className={cn(
                    "flex items-center justify-center gap-2 w-full px-6 py-4 rounded-xl font-semibold transition-all",
                    "bg-gradient-to-r from-blue-600 to-blue-500 text-white",
                    "hover:from-blue-700 hover:to-blue-600",
                    "shadow-lg shadow-blue-500/25 hover:shadow-xl hover:shadow-blue-500/30",
                    "active:scale-[0.98]",
                  )}
                >
                  <ExternalLink className="w-5 h-5" />
                  {t("drawer.tradeOnBinance", { symbol: selectedPoint.symbol })}
                </a>
              </div>

              {/* Disclaimer */}
              <div className="px-6 pb-6">
                <div className="p-3 bg-amber-50 border border-amber-200 rounded-lg">
                  <p className="text-xs text-amber-700 text-center">
                    ⚠️
                    {t("drawer.disclaimer")}
                  </p>
                </div>
              </div>
            </div>
          </motion.div>
        </>
      )}
    </AnimatePresence>
  );
}
