"""
MACD (Moving Average Convergence Divergence) Implementation

The MACD is a trend-following momentum indicator that shows the relationship
between two exponential moving averages of a security's price.

Components:
- DIF (MACD Line): EMA(12) - EMA(26)
- DEA (Signal Line): EMA of DIF with period 9
- Histogram: DIF - DEA

Parameters:
- Fast Period: 12
- Slow Period: 26
- Signal Period: 9
"""

from typing import List, Optional
import numpy as np
from dataclasses import dataclass


@dataclass
class MACDResult:
    """MACD calculation result"""
    dif: List[float]          # MACD Line (Fast EMA - Slow EMA)
    dea: List[float]          # Signal Line (EMA of DIF)
    histogram: List[float]    # DIF - DEA
    ema12: List[float]        # Fast EMA
    ema26: List[float]        # Slow EMA


def calculate_ema(prices: List[float], period: int) -> List[float]:
    """
    Calculate Exponential Moving Average.
    
    EMA = Price × K + Previous_EMA × (1 - K)
    K = 2 / (period + 1)
    
    Args:
        prices: List of prices
        period: EMA period
    
    Returns:
        List of EMA values
    """
    if len(prices) == 0:
        return []
    
    prices_arr = np.array(prices)
    n = len(prices_arr)
    ema = np.zeros(n)
    
    # Multiplier
    k = 2 / (period + 1)
    
    # First EMA value = SMA of first 'period' values
    ema[:period] = np.mean(prices_arr[:period])
    
    # If we don't have enough data, use available data for first EMA
    if n < period:
        ema[0] = prices_arr[0]
        for i in range(1, n):
            ema[i] = prices_arr[i] * k + ema[i-1] * (1 - k)
        return ema.tolist()
    
    # Calculate first EMA using SMA
    sma = np.mean(prices_arr[:period])
    ema[period - 1] = sma
    
    # Calculate subsequent EMA values
    for i in range(period, n):
        ema[i] = prices_arr[i] * k + ema[i-1] * (1 - k)
    
    return ema.tolist()


def calculate_macd(
    closes: List[float],
    fast_period: int = 12,
    slow_period: int = 26,
    signal_period: int = 9
) -> MACDResult:
    """
    Calculate MACD indicator.
    
    Args:
        closes: List of closing prices
        fast_period: Fast EMA period (default 12)
        slow_period: Slow EMA period (default 26)
        signal_period: Signal line period (default 9)
    
    Returns:
        MACDResult containing DIF, DEA, Histogram, and EMA values
    """
    if len(closes) < slow_period + signal_period:
        raise ValueError(
            f"Need at least {slow_period + signal_period} prices for MACD calculation"
        )

    # Calculate EMAs
    ema12 = calculate_ema(closes, fast_period)
    ema26 = calculate_ema(closes, slow_period)
    
    # Calculate DIF (MACD Line)
    dif = np.array(ema12) - np.array(ema26)
    
    # Calculate DEA (Signal Line) - EMA of DIF
    # Start from index slow_period - 1 where both EMAs are valid
    valid_dif = dif[slow_period - 1:].tolist()
    dea_partial = calculate_ema(valid_dif, signal_period)
    
    # Pad DEA to match original length
    dea = [0.0] * (slow_period - 1) + dea_partial
    
    # Calculate Histogram
    histogram = np.array(dif) - np.array(dea)
    
    # Zero out invalid initial values
    valid_start = slow_period + signal_period - 2
    for i in range(valid_start):
        dif[i] = 0.0
        dea[i] = 0.0
        histogram[i] = 0.0
    
    return MACDResult(
        dif=dif.tolist(),
        dea=dea,
        histogram=histogram.tolist(),
        ema12=ema12,
        ema26=ema26
    )


def get_macd_signal(
    dif: float,
    dea: float,
    histogram: float,
    prev_histogram: Optional[float] = None
) -> str:
    """
    Determine MACD signal.
    
    Returns:
        'BULLISH' - Positive histogram or bullish crossover
        'BEARISH' - Negative histogram or bearish crossover
        'NEUTRAL' - No clear signal
    """
    # Check for crossover
    if prev_histogram is not None:
        if histogram > 0 and prev_histogram <= 0:
            return "BULLISH_CROSS"
        elif histogram < 0 and prev_histogram >= 0:
            return "BEARISH_CROSS"
    
    # Check histogram direction
    if histogram > 0:
        return "BULLISH"
    elif histogram < 0:
        return "BEARISH"
    
    return "NEUTRAL"


def calculate_histogram_area(
    histogram: List[float],
    start_idx: int,
    end_idx: int
) -> float:
    """
    Calculate the area under the histogram (sum of absolute values).
    
    Args:
        histogram: List of histogram values
        start_idx: Start index
        end_idx: End index (exclusive)
    
    Returns:
        Sum of absolute histogram values
    """
    if start_idx < 0 or end_idx > len(histogram) or start_idx >= end_idx:
        return 0.0
    
    return sum(abs(h) for h in histogram[start_idx:end_idx])


def is_histogram_converging(
    histogram: List[float],
    pivots: List[int],
    lookback: int = 10
) -> bool:
    """
    Check if histogram momentum is converging (decreasing area between pivots).
    
    This is used in triple divergence detection (Condition 3).
    
    Args:
        histogram: List of histogram values
        pivots: List of pivot indices
        lookback: Number of bars to consider for area calculation
    
    Returns:
        True if areas are converging (each wave has less momentum)
    """
    if len(pivots) < 3:
        return False
    
    areas = []
    for pivot in pivots[-3:]:  # Last 3 pivots
        start = max(0, pivot - lookback)
        end = min(len(histogram), pivot + lookback)
        area = calculate_histogram_area(histogram, start, end)
        areas.append(area)
    
    # Check if areas are decreasing
    return areas[0] > areas[1] > areas[2]
