import { useEffect, useRef, useState, useCallback, useMemo } from "react";
import { useTranslation } from "react-i18next";
import * as echarts from "echarts";
import type { ECharts } from "echarts";
import type { QuadrantPoint } from "../types/quadrant";
import { getZoneColor, getZoneLabelKey } from "../types/quadrant";
import { useQuadrantStore } from "../store/quadrantStore";
import { cn } from "../utils/cn";
import { RefreshCw, AlertTriangle } from "lucide-react";

type QuadrantChartOption = Record<string, unknown>;

interface QuadrantChartProps {
  className?: string;
}

export function QuadrantChart({ className }: QuadrantChartProps) {
  const { t } = useTranslation();
  const chartRef = useRef<HTMLDivElement>(null);
  const chartInstance = useRef<ECharts | null>(null);
  const [containerReady, setContainerReady] = useState(false);

  const rawPoints = useQuadrantStore((state) => state.points);
  const filters = useQuadrantStore((state) => state.filters);
  const openDrawer = useQuadrantStore((state) => state.openDrawer);
  const refreshData = useQuadrantStore((state) => state.refreshData);
  const loading = useQuadrantStore((state) => state.loading);
  const error = useQuadrantStore((state) => state.error);

  const pointMap = useMemo(
    () => new Map(rawPoints.map((point) => [point.id, point])),
    [rawPoints],
  );

  const points = useMemo(() => {
    let filtered = rawPoints;
    if (filters.interval !== "ALL") {
      filtered = filtered.filter((p) => p.interval === filters.interval);
    }
    if (filters.minScore > 0) {
      filtered = filtered.filter((p) => Math.abs(p.score) >= filters.minScore);
    }
    if (!filters.showNeutral) {
      filtered = filtered.filter((p) => p.zone !== "NEUTRAL");
    }
    if (filters.symbolFilter.trim()) {
      const query = filters.symbolFilter.toLowerCase().trim();
      filtered = filtered.filter((p) => p.symbol.toLowerCase().includes(query));
    }
    return filtered;
  }, [rawPoints, filters]);

  useEffect(() => {
    refreshData();
  }, [refreshData]);

  const openDrawerRef = useRef(openDrawer);
  openDrawerRef.current = openDrawer;

  useEffect(() => {
    const element = chartRef.current;
    if (!element) return;

    let mounted = true;
    let frameId = 0;

    const updateReadyState = () => {
      if (!mounted || !chartRef.current) return;
      const ready =
        chartRef.current.clientWidth > 0 && chartRef.current.clientHeight > 0;
      setContainerReady((prev) => (prev === ready ? prev : ready));
      if (!ready) {
        frameId = window.requestAnimationFrame(updateReadyState);
      }
    };

    updateReadyState();

    const resizeObserver = new ResizeObserver(() => {
      updateReadyState();
      chartInstance.current?.resize();
    });
    resizeObserver.observe(element);

    return () => {
      mounted = false;
      if (frameId) window.cancelAnimationFrame(frameId);
      resizeObserver.disconnect();
    };
  }, []);

  const handleClick = useCallback(
    (params: unknown) => {
      const p = params as {
        componentType?: string;
        seriesType?: string;
        data?: unknown;
      };
      if (
        p.componentType === "series" &&
        p.seriesType === "scatter" &&
        Array.isArray(p.data)
      ) {
        const pointId = p.data[6] as string;
        const point = pointMap.get(pointId);
        if (point) openDrawerRef.current(point);
      }
    },
    [pointMap],
  );

  const scatterData = useMemo(
    () =>
      points.map((point) => [
        point.rsi,
        point.score,
        point.symbol,
        point.interval,
        point.zone,
        point.price,
        point.id,
      ]),
    [points],
  );

  const tooltipFormatter = useCallback(
    (params: unknown) => {
      const p = params as { data: (string | number)[] };
      const [rsi, score, symbol, interval, zone, price] = p.data;
      return [
        `<div><strong>${symbol}</strong> <span style="color:#6b7280">${interval}</span></div>`,
        `<div>${t("chart.tooltip.zone")}: <span style="color:${getZoneColor(zone as QuadrantPoint["zone"])}">${t(getZoneLabelKey(zone as QuadrantPoint["zone"]))}</span></div>`,
        `<div>RSI: ${Number(rsi).toFixed(1)}</div>`,
        `<div>${t("chart.tooltip.price")}: $${Number(price).toFixed(Number(price) >= 1 ? 2 : 6)}</div>`,
        `<div>${t("drawer.signalScore")}: ${Number(score) > 0 ? "+" : ""}${score}</div>`,
      ].join("");
    },
    [t],
  );

  const baseOption = useMemo<QuadrantChartOption>(
    () => ({
      backgroundColor: "transparent",
      animation: false,
      grid: {
        left: "10%",
        right: "6%",
        top: "12%",
        bottom: "14%",
        containLabel: false,
      },
      xAxis: {
        type: "value",
        min: 0,
        max: 100,
        name: t("chart.xAxis"),
        nameLocation: "middle",
        nameGap: 40,
        nameTextStyle: {
          fontSize: 14,
          fontWeight: 600,
          color: "#374151",
          fontFamily: "Inter, sans-serif",
        },
        axisLine: { show: true, lineStyle: { color: "#e5e7eb", width: 2 } },
        splitLine: {
          show: true,
          lineStyle: { color: "#f3f4f6", type: "solid" },
        },
        axisLabel: {
          color: "#9ca3af",
          fontSize: 11,
          fontFamily: "JetBrains Mono, monospace",
        },
        axisTick: { show: false },
      },
      yAxis: {
        type: "value",
        min: -100,
        max: 100,
        name: t("chart.yAxis"),
        nameLocation: "middle",
        nameGap: 60,
        nameTextStyle: {
          fontSize: 14,
          fontWeight: 600,
          color: "#374151",
          fontFamily: "Inter, sans-serif",
        },
        axisLine: { show: true, lineStyle: { color: "#e5e7eb", width: 2 } },
        splitLine: {
          show: true,
          lineStyle: { color: "#f3f4f6", type: "solid" },
        },
        axisLabel: {
          color: "#9ca3af",
          fontSize: 11,
          fontFamily: "JetBrains Mono, monospace",
          formatter: (value: number) => (value > 0 ? `+${value}` : `${value}`),
        },
        axisTick: { show: false },
      },
      tooltip: {
        trigger: "item",
        confine: true,
        borderColor: "#e5e7eb",
        borderWidth: 1,
        borderRadius: 10,
        padding: [10, 12],
        backgroundColor: "rgba(255,255,255,0.98)",
        formatter: tooltipFormatter,
        textStyle: { fontFamily: "Inter, sans-serif", fontSize: 12 },
      },
      graphic: [
        {
          type: "rect",
          z: 0,
          left: "10%",
          top: "12%",
          shape: { width: 180, height: 180 },
          style: { fill: "rgba(34, 197, 94, 0.08)" },
        },
        {
          type: "rect",
          z: 0,
          right: "6%",
          bottom: "14%",
          shape: { width: 180, height: 180 },
          style: { fill: "rgba(239, 68, 68, 0.08)" },
        },
        {
          type: "text",
          z: 1,
          left: "13%",
          top: "15%",
          style: {
            text: t("chart.zones.goldenLong"),
            fill: "rgba(34, 197, 94, 0.6)",
            font: "bold 13px Inter, sans-serif",
          },
        },
        {
          type: "text",
          z: 1,
          right: "9%",
          bottom: "18%",
          style: {
            text: t("chart.zones.goldenShort"),
            fill: "rgba(239, 68, 68, 0.6)",
            font: "bold 13px Inter, sans-serif",
          },
        },
      ],
      series: [
        {
          id: "quadrant-scatter",
          type: "scatter",
          data: [],
          symbolSize: (val: (string | number)[]) => {
            const score = Math.abs(Number(val[1]));
            if (score >= 80) return 40;
            if (score >= 60) return 34;
            if (score >= 40) return 28;
            return 22;
          },
          itemStyle: {
            color: (params: unknown) => {
              const p = params as { value: (string | number)[] };
              return getZoneColor(p.value[4] as QuadrantPoint["zone"]);
            },
            borderColor: "#fff",
            borderWidth: 1.5,
            shadowBlur: 2,
            shadowColor: "rgba(0,0,0,0.10)",
          },
          emphasis: {
            scale: 1.08,
            itemStyle: {
              shadowBlur: 4,
              shadowColor: "rgba(0,0,0,0.12)",
            },
          },
          label: {
            show: scatterData.length <= 500,
            formatter: (params: unknown) => {
              const value = (params as { value: (string | number)[] }).value;
              return String(value[2]).replace("USDT", "");
            },
            position: "inside",
            color: "#fff",
            fontSize: 9,
            fontWeight: 700,
            fontFamily: "JetBrains Mono, monospace",
          },
          labelLayout: { hideOverlap: true },
          z: 10,
          clip: true,
        },
        {
          type: "line",
          data: [],
          silent: true,
          z: 5,
          markLine: {
            silent: true,
            symbol: "none",
            lineStyle: { type: "dashed", width: 2 },
            label: {
              fontSize: 11,
              fontFamily: "JetBrains Mono, monospace",
              fontWeight: 600,
              color: "inherit",
              distance: 6,
            },
            data: [
              {
                xAxis: 30,
                lineStyle: { color: "#22c55e", width: 2 },
                label: { formatter: "RSI 30", position: "insideEndTop" },
              },
              {
                xAxis: 70,
                lineStyle: { color: "#ef4444", width: 2 },
                label: { formatter: "RSI 70", position: "insideEndTop" },
              },
              {
                yAxis: 80,
                lineStyle: { color: "#22c55e", width: 2 },
                label: { formatter: "+80", position: "insideEndBottom" },
              },
              {
                yAxis: -80,
                lineStyle: { color: "#ef4444", width: 2 },
                label: { formatter: "-80", position: "insideEndTop" },
              },
              {
                xAxis: 50,
                lineStyle: { color: "#d1d5db", type: "solid", width: 1 },
                label: { show: false },
              },
              {
                yAxis: 0,
                lineStyle: { color: "#d1d5db", type: "solid", width: 1 },
                label: { show: false },
              },
            ],
          },
        },
      ],
    }),
    [scatterData.length, t, tooltipFormatter],
  );

  useEffect(() => {
    if (!chartRef.current || !containerReady) return;

    if (!chartInstance.current) {
      chartInstance.current = echarts.init(chartRef.current, undefined, {
        renderer: "canvas",
      });
      chartInstance.current.setOption(baseOption, {
        notMerge: true,
        lazyUpdate: true,
      });
      chartInstance.current.on("click", handleClick);
    }

    const chart = chartInstance.current;
    chart.setOption(
      {
        xAxis: { name: t("chart.xAxis") },
        yAxis: { name: t("chart.yAxis") },
        tooltip: { formatter: tooltipFormatter },
        graphic: baseOption.graphic,
        series: [
          {
            id: "quadrant-scatter",
            label: { show: scatterData.length <= 500 },
          },
        ],
      },
      { notMerge: false, lazyUpdate: true },
    );
    chart.resize();

    return () => {
      chart.off("click", handleClick);
      chart.on("click", handleClick);
    };
  }, [
    baseOption,
    containerReady,
    handleClick,
    scatterData.length,
    t,
    tooltipFormatter,
  ]);

  useEffect(() => {
    if (!chartInstance.current || !containerReady) return;
    chartInstance.current.setOption(
      {
        series: [{ id: "quadrant-scatter", data: scatterData }],
      },
      { notMerge: false, lazyUpdate: true },
    );
  }, [containerReady, scatterData]);

  useEffect(() => {
    return () => {
      if (chartInstance.current) {
        chartInstance.current.dispose();
        chartInstance.current = null;
      }
    };
  }, []);

  if (loading && rawPoints.length === 0) {
    return (
      <div
        className={cn(
          "w-full h-full min-h-[400px] flex items-center justify-center",
          className,
        )}
      >
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 border-4 border-gray-200 border-t-blue-500 rounded-full animate-spin" />
          <span className="text-gray-500 font-medium">
            {t("chart.loading")}
          </span>
        </div>
      </div>
    );
  }

  if (error && rawPoints.length === 0) {
    return (
      <div
        className={cn(
          "w-full h-full min-h-[400px] flex flex-col items-center justify-center gap-4",
          className,
        )}
      >
        <div className="flex flex-col items-center gap-4 p-8 rounded-2xl bg-red-50 border border-red-100">
          <AlertTriangle className="w-12 h-12 text-red-500" />
          <div className="text-center">
            <p className="text-gray-700 font-medium mb-1">
              {t("chart.loadFailed")}
            </p>
            <p className="text-gray-500 text-sm">{error}</p>
          </div>
          <button
            onClick={refreshData}
            className="flex items-center gap-2 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-colors font-medium"
          >
            <RefreshCw className="w-4 h-4" />
            {t("common.retry")}
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className={cn("relative w-full h-full min-h-[400px]", className)}>
      <button
        onClick={refreshData}
        disabled={loading}
        className={cn(
          "absolute top-3 right-3 z-10 p-2 rounded-lg transition-all",
          "bg-white/90 backdrop-blur-sm border border-gray-200 shadow-sm",
          "hover:bg-white hover:shadow-md",
          "disabled:opacity-50 disabled:cursor-not-allowed",
        )}
        title={t("common.refresh")}
      >
        <RefreshCw
          className={cn("w-4 h-4 text-gray-600", loading && "animate-spin")}
        />
      </button>

      {error && rawPoints.length > 0 && (
        <div className="absolute left-3 bottom-3 z-10 rounded-lg bg-amber-50 border border-amber-200 px-3 py-2 text-xs text-amber-700 shadow-sm">
          {error}
        </div>
      )}

      {loading && rawPoints.length > 0 && (
        <div className="absolute inset-0 flex items-center justify-center bg-white/35 z-10 pointer-events-none">
          <div className="flex items-center gap-2 px-4 py-2 bg-white rounded-lg shadow-lg border border-gray-100">
            <div className="w-4 h-4 border-2 border-gray-200 border-t-blue-500 rounded-full animate-spin" />
            <span className="text-gray-600 text-sm font-medium">
              {t("common.refreshing")}
            </span>
          </div>
        </div>
      )}

      {!loading && !error && points.length === 0 && (
        <div className="absolute inset-0 flex items-center justify-center text-sm text-gray-500 z-10 pointer-events-none">
          No points match the current filters.
        </div>
      )}

      <div
        ref={chartRef}
        className="w-full h-full"
        style={{ width: "100%", height: "100%" }}
      />
    </div>
  );
}
