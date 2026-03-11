import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  createChart,
  ColorType,
  CrosshairMode,
  type IChartApi,
  type CandlestickData,
  type HistogramData,
  type ISeriesApi,
  type Time,
  LineWidth,
} from "lightweight-charts";
import type { QuadrantPoint } from "../types/quadrant";
import { klineApi, type KlineDataResponse } from "../services/api";
import { cn } from "../utils/cn";

interface KlineChartProps {
  point: QuadrantPoint;
  className?: string;
}

const COLORS = {
  up: "#22c55e",
  down: "#ef4444",
  volume: {
    up: "rgba(34, 197, 94, 0.4)",
    down: "rgba(239, 68, 68, 0.4)",
  },
  rsi: {
    line: "#8b5cf6",
    overbought: "#ef4444",
    oversold: "#22c55e",
    middle: "#d1d5db",
  },
  macd: {
    line: "#3b82f6",
    signal: "#f59e0b",
    histogram: {
      up: "rgba(34, 197, 94, 0.6)",
      down: "rgba(239, 68, 68, 0.6)",
    },
  },
  grid: "#f3f4f6",
  text: "#6b7280",
  border: "#e5e7eb",
};

const createCommonOptions = () => ({
  layout: {
    background: { type: ColorType.Solid, color: "transparent" },
    textColor: COLORS.text,
    fontFamily: "Inter, -apple-system, sans-serif",
    fontSize: 11,
  },
  grid: {
    vertLines: { color: COLORS.grid, style: 1 },
    horzLines: { color: COLORS.grid, style: 1 },
  },
  crosshair: {
    mode: CrosshairMode.Normal,
    vertLine: {
      color: "#94a3b8",
      width: 1 as LineWidth,
      style: 2,
      labelBackgroundColor: "#475569",
    },
    horzLine: {
      color: "#94a3b8",
      width: 1 as LineWidth,
      style: 2,
      labelBackgroundColor: "#475569",
    },
  },
  rightPriceScale: {
    borderColor: COLORS.border,
    scaleMargins: { top: 0.1, bottom: 0.1 },
    borderVisible: true,
    ticksVisible: false,
  },
  timeScale: {
    borderColor: COLORS.border,
    timeVisible: true,
    secondsVisible: false,
  },
  handleScroll: {
    vertTouchDrag: false,
  },
});

interface ChartHandles {
  chart: IChartApi;
  candleSeries: ISeriesApi<"Candlestick">;
  volumeSeries: ISeriesApi<"Histogram">;
}

function getSize(node: HTMLDivElement | null) {
  return {
    width: Math.max(node?.clientWidth ?? 0, 1),
    height: Math.max(node?.clientHeight ?? 0, 1),
  };
}

export function KlineChart({ point, className }: KlineChartProps) {
  const { t, i18n } = useTranslation();
  const mainChartRef = useRef<HTMLDivElement>(null);
  const rsiChartRef = useRef<HTMLDivElement>(null);
  const macdChartRef = useRef<HTMLDivElement>(null);
  const mainChartInstance = useRef<ChartHandles | null>(null);
  const rsiChartInstance = useRef<IChartApi | null>(null);
  const macdChartInstance = useRef<IChartApi | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [retryKey, setRetryKey] = useState(0);
  const [divergences, setDivergences] = useState<
    KlineDataResponse["divergences"]
  >([]);
  const [dataState, setDataState] = useState<{
    candles: KlineDataResponse["candles"];
    indicators: KlineDataResponse["indicators"];
    divergences: KlineDataResponse["divergences"];
  }>({ candles: [], indicators: [], divergences: [] });
  const requestAbortRef = useRef<AbortController | null>(null);

  const hasIndicators = useMemo(
    () =>
      dataState.indicators.some(
        (item) =>
          Number.isFinite(item.rsi) ||
          Number.isFinite(item.macd) ||
          Number.isFinite(item.macdSignal) ||
          Number.isFinite(item.macdHistogram),
      ),
    [dataState.indicators],
  );

  const handleRetry = () => {
    setError(null);
    setRetryKey((prev) => prev + 1);
  };

  useEffect(() => {
    const waitForSizedRefs = () =>
      new Promise<void>((resolve) => {
        const check = () => {
          const main = mainChartRef.current;
          const rsi = rsiChartRef.current;
          const macd = macdChartRef.current;
          if (
            main &&
            rsi &&
            macd &&
            main.clientWidth > 0 &&
            main.clientHeight > 0 &&
            rsi.clientWidth > 0 &&
            rsi.clientHeight > 0 &&
            macd.clientWidth > 0 &&
            macd.clientHeight > 0
          ) {
            resolve();
            return;
          }
          requestAnimationFrame(check);
        };
        check();
      });

    requestAbortRef.current?.abort();
    const abortController = new AbortController();
    requestAbortRef.current = abortController;

    const fetchData = async () => {
      try {
        await waitForSizedRefs();
        setLoading(true);
        setError(null);

        const response = await klineApi.getKline(point.symbol, {
          interval: point.interval || "1d",
          limit: 200,
          signal: abortController.signal,
          timeoutMs: 8000,
        });

        const sortedCandles = [...response.candles].sort(
          (a, b) => a.time - b.time,
        );
        const sortedIndicators = [...response.indicators].sort(
          (a, b) => a.time - b.time,
        );
        const sortedDivergences = [...response.divergences].sort(
          (a, b) => a.time - b.time,
        );

        const seenTimestamps = new Set<number>();
        const uniqueDivergences = sortedDivergences.filter((item) => {
          if (seenTimestamps.has(item.time)) return false;
          seenTimestamps.add(item.time);
          return true;
        });

        setDivergences(uniqueDivergences);
        setDataState({
          candles: sortedCandles,
          indicators: sortedIndicators,
          divergences: uniqueDivergences,
        });
        setLoading(false);
      } catch (err) {
        if (err instanceof DOMException && err.name === "AbortError") return;
        let errorMsg = t("kline.chartError");
        if (err instanceof TypeError && err.message.includes("fetch")) {
          errorMsg = t("kline.networkError");
        } else if (err instanceof Error) {
          if (
            err.message.includes("404") ||
            err.message.includes("Not Found")
          ) {
            errorMsg = t("kline.noData");
          } else if (
            err.message.includes("Network") ||
            err.message.includes("Failed to fetch")
          ) {
            errorMsg = t("kline.networkError");
          } else if (err.message.includes("timeout")) {
            errorMsg = t("kline.timeoutError");
          }
        }
        setError(errorMsg);
        setLoading(false);
      }
    };

    fetchData();

    return () => {
      abortController.abort();
      if (requestAbortRef.current === abortController) {
        requestAbortRef.current = null;
      }
    };
  }, [point.id, point.symbol, point.interval, retryKey, i18n.language, t]);

  useEffect(() => {
    if (!mainChartRef.current || !rsiChartRef.current || !macdChartRef.current)
      return;

    if (!mainChartInstance.current) {
      const mainSize = getSize(mainChartRef.current);
      const chart = createChart(mainChartRef.current, {
        ...createCommonOptions(),
        width: mainSize.width,
        height: mainSize.height,
      });
      const candleSeries = chart.addCandlestickSeries({
        upColor: COLORS.up,
        downColor: COLORS.down,
        borderUpColor: COLORS.up,
        borderDownColor: COLORS.down,
        wickUpColor: COLORS.up,
        wickDownColor: COLORS.down,
        borderVisible: false,
      });
      const volumeSeries = chart.addHistogramSeries({
        priceFormat: { type: "volume" },
        priceScaleId: "volume",
      });
      volumeSeries
        .priceScale()
        .applyOptions({ scaleMargins: { top: 0.75, bottom: 0 } });
      mainChartInstance.current = { chart, candleSeries, volumeSeries };
    }

    if (!rsiChartInstance.current) {
      const rsiSize = getSize(rsiChartRef.current);
      rsiChartInstance.current = createChart(rsiChartRef.current, {
        ...createCommonOptions(),
        width: rsiSize.width,
        height: rsiSize.height,
      });
    }

    if (!macdChartInstance.current) {
      const macdSize = getSize(macdChartRef.current);
      macdChartInstance.current = createChart(macdChartRef.current, {
        ...createCommonOptions(),
        width: macdSize.width,
        height: macdSize.height,
      });
    }

    const resize = () => {
      if (mainChartInstance.current) {
        const size = getSize(mainChartRef.current);
        mainChartInstance.current.chart.applyOptions(size);
      }
      if (rsiChartInstance.current) {
        rsiChartInstance.current.applyOptions(getSize(rsiChartRef.current));
      }
      if (macdChartInstance.current) {
        macdChartInstance.current.applyOptions(getSize(macdChartRef.current));
      }
    };

    const resizeObserver = new ResizeObserver(() => resize());
    resizeObserver.observe(mainChartRef.current);
    resizeObserver.observe(rsiChartRef.current);
    resizeObserver.observe(macdChartRef.current);

    return () => resizeObserver.disconnect();
  }, []);

  useEffect(() => {
    if (!mainChartInstance.current) return;

    const { chart, candleSeries, volumeSeries } = mainChartInstance.current;
    const candleData: CandlestickData<Time>[] = dataState.candles.map(
      (candle) => ({
        time: candle.time as Time,
        open: candle.open,
        high: candle.high,
        low: candle.low,
        close: candle.close,
      }),
    );
    candleSeries.setData(candleData);

    const volumeData: HistogramData<Time>[] = dataState.candles.map(
      (candle) => ({
        time: candle.time as Time,
        value: candle.volume,
        color:
          candle.close >= candle.open ? COLORS.volume.up : COLORS.volume.down,
      }),
    );
    volumeSeries.setData(volumeData);

    const markers = dataState.divergences.map((item) => ({
      time: item.time as Time,
      position:
        item.type === "BULLISH" ? ("belowBar" as const) : ("aboveBar" as const),
      color: item.type === "BULLISH" ? COLORS.up : COLORS.down,
      shape:
        item.type === "BULLISH" ? ("arrowUp" as const) : ("arrowDown" as const),
      text: `P${item.wave}`,
      size: 2,
    }));
    candleSeries.setMarkers(markers);

    chart.timeScale().fitContent();
  }, [dataState.candles, dataState.divergences]);

  useEffect(() => {
    const rsiChart = rsiChartInstance.current;
    const macdChart = macdChartInstance.current;
    if (!rsiChart || !macdChart) return;

    const validRsiData = dataState.indicators
      .filter((item) => Number.isFinite(item.rsi))
      .map((item) => ({ time: item.time as Time, value: item.rsi }));

    const validMacdData = dataState.indicators.filter(
      (item) =>
        Number.isFinite(item.macd) &&
        !(
          item.macd === 0 &&
          (item.macdSignal === 0 || item.macdSignal == null) &&
          (item.macdHistogram === 0 || item.macdHistogram == null)
        ),
    );

    rsiChart.remove();
    macdChart.remove();
    rsiChartInstance.current = null;
    macdChartInstance.current = null;

    if (rsiChartRef.current) {
      rsiChartInstance.current = createChart(rsiChartRef.current, {
        ...createCommonOptions(),
        ...getSize(rsiChartRef.current),
      });
    }
    if (macdChartRef.current) {
      macdChartInstance.current = createChart(macdChartRef.current, {
        ...createCommonOptions(),
        ...getSize(macdChartRef.current),
      });
    }

    if (rsiChartInstance.current && validRsiData.length > 0) {
      const rsiSeries = rsiChartInstance.current.addLineSeries({
        color: COLORS.rsi.line,
        lineWidth: 2,
        priceFormat: { type: "price", precision: 1, minMove: 0.1 },
      });
      rsiSeries.setData(validRsiData);
      rsiSeries.createPriceLine({
        price: 30,
        color: COLORS.rsi.oversold,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: false,
      });
      rsiSeries.createPriceLine({
        price: 50,
        color: COLORS.rsi.middle,
        lineWidth: 1,
        lineStyle: 1,
        axisLabelVisible: false,
      });
      rsiSeries.createPriceLine({
        price: 70,
        color: COLORS.rsi.overbought,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: false,
      });
      rsiChartInstance.current.timeScale().fitContent();
    }

    if (macdChartInstance.current && validMacdData.length > 0) {
      const histogram = macdChartInstance.current.addHistogramSeries({
        priceFormat: { type: "price", precision: 2 },
      });
      histogram.setData(
        validMacdData
          .filter((item) => item.macdHistogram != null)
          .map((item) => ({
            time: item.time as Time,
            value: item.macdHistogram,
            color:
              item.macdHistogram >= 0
                ? COLORS.macd.histogram.up
                : COLORS.macd.histogram.down,
          })),
      );

      const macdLine = macdChartInstance.current.addLineSeries({
        color: COLORS.macd.line,
        lineWidth: 2,
        priceFormat: { type: "price", precision: 2 },
      });
      macdLine.setData(
        validMacdData.map((item) => ({
          time: item.time as Time,
          value: item.macd,
        })),
      );

      const signalData = validMacdData.filter(
        (item) => item.macdSignal != null,
      );
      if (signalData.length > 0) {
        const signal = macdChartInstance.current.addLineSeries({
          color: COLORS.macd.signal,
          lineWidth: 2,
          priceFormat: { type: "price", precision: 2 },
        });
        signal.setData(
          signalData.map((item) => ({
            time: item.time as Time,
            value: item.macdSignal,
          })),
        );
      }

      macdLine.createPriceLine({
        price: 0,
        color: COLORS.rsi.middle,
        lineWidth: 1,
        lineStyle: 1,
        axisLabelVisible: false,
      });
      macdChartInstance.current.timeScale().fitContent();
    }
  }, [dataState.indicators]);

  useEffect(() => {
    return () => {
      requestAbortRef.current?.abort();
      mainChartInstance.current?.chart.remove();
      rsiChartInstance.current?.remove();
      macdChartInstance.current?.remove();
      mainChartInstance.current = null;
      rsiChartInstance.current = null;
      macdChartInstance.current = null;
    };
  }, []);

  return (
    <div className={cn("relative w-full h-full flex flex-col", className)}>
      {loading && (
        <div className="absolute inset-0 flex items-center justify-center bg-white/80 z-10">
          <div className="flex flex-col items-center gap-3">
            <div className="w-8 h-8 border-2 border-gray-200 border-t-blue-500 rounded-full animate-spin" />
            <span className="text-sm text-gray-500">
              {t("kline.chartLoading")}
            </span>
          </div>
        </div>
      )}

      {error && !loading && (
        <div className="absolute inset-0 flex items-center justify-center bg-white/80 z-10">
          <div className="flex flex-col items-center gap-4 p-6 rounded-xl bg-red-50 border border-red-100">
            <span className="text-sm font-medium text-gray-700">
              {t("kline.loadFailed")}
            </span>
            <span className="text-xs text-gray-500">{error}</span>
            <button
              onClick={handleRetry}
              className="flex items-center gap-2 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-colors text-sm font-medium"
            >
              {t("common.retry")}
            </button>
          </div>
        </div>
      )}

      <div className="flex-1 relative" style={{ minHeight: "200px" }}>
        <div ref={mainChartRef} className="w-full h-full" />
        <div className="absolute top-3 left-3 flex items-center gap-2">
          <span className="px-2 py-1 text-xs font-semibold bg-white/90 backdrop-blur-sm rounded-md shadow-sm border border-gray-100">
            {t("kline.candleChart")}
          </span>
          <span className="px-2 py-1 text-xs font-medium text-gray-600 bg-white/90 backdrop-blur-sm rounded-md shadow-sm border border-gray-100">
            {point.symbol}
          </span>
        </div>
      </div>

      <div className="h-32 relative border-t border-gray-100">
        <div ref={rsiChartRef} className="w-full h-full" />
        <div className="absolute top-2 left-3 flex items-center gap-2">
          <span className="px-2 py-0.5 text-xs font-semibold rounded text-purple-600 bg-purple-50 border border-purple-100">
            {t("kline.rsiLabel")}
          </span>
          {!hasIndicators && !loading && (
            <span className="text-xs text-gray-400">
              Indicators unavailable for this symbol.
            </span>
          )}
        </div>
      </div>

      <div className="h-36 relative border-t border-gray-100">
        <div ref={macdChartRef} className="w-full h-full" />
        <div className="absolute top-2 left-3 flex items-center gap-2">
          <span className="px-2 py-0.5 text-xs font-semibold rounded text-blue-600 bg-blue-50 border border-blue-100">
            {t("kline.macdLabel")}
          </span>
          {!hasIndicators && !loading && (
            <span className="text-xs text-gray-400">
              Using candle data only.
            </span>
          )}
        </div>
      </div>

      <div className="border-t border-gray-200 bg-gray-50/50 px-4 py-3">
        <div className="flex items-center justify-between">
          <span className="text-xs font-semibold text-gray-600">
            {t("kline.divergenceSignals")}
          </span>
          <div className="flex items-center gap-4">
            {divergences.length > 0 ? (
              divergences.slice(-3).map((d, idx) => (
                <span
                  key={`${d.time}-${idx}`}
                  className={cn(
                    "px-2 py-1 text-xs font-medium rounded-md border",
                    d.type === "BULLISH"
                      ? "bg-green-50 text-green-700 border-green-200"
                      : "bg-red-50 text-red-700 border-red-200",
                  )}
                >
                  {d.type === "BULLISH"
                    ? t("kline.bullishDivergence")
                    : t("kline.bearishDivergence")}{" "}
                  P{d.wave}
                </span>
              ))
            ) : (
              <span className="text-xs text-gray-400">
                {t("kline.noSignals")}
              </span>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
