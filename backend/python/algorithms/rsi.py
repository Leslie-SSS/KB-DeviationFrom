"""
RSI (Relative Strength Index) - Wilder's Smoothing Implementation

The RSI is a momentum oscillator that measures the speed and change of price movements.
Wilder's RSI uses a specific smoothing method that differs from standard EMA.

Formula:
- RS = Average Gain / Average Loss
- RSI = 100 - (100 / (1 + RS))

Wilder's Smoothing:
- First Average = SMA(period)
- Subsequent = (Previous Average × (period-1) + Current) / period
"""

from typing import List
import numpy as np
from dataclasses import dataclass


@dataclass
class RSIResult:
    """RSI calculation result"""
    values: List[float]
    avg_gains: List[float]
    avg_losses: List[float]


def calculate_wilder_rsi(
    closes: List[float],
    period: int = 14,
    fill_na: bool = True
) -> RSIResult:
    """
    Calculate RSI using Wilder's Smoothing method.
    
    Args:
        closes: List of closing prices
        period: RSI period (default 14)
        fill_na: If True, fill initial values with 50 (neutral RSI)
    
    Returns:
        RSIResult containing RSI values and average gains/losses
    """
    if len(closes) < period + 1:
        raise ValueError(f"Need at least {period + 1} prices for RSI calculation")
    
    n = len(closes)
    closes_arr = np.array(closes)
    
    # Calculate price changes
    changes = np.diff(closes_arr)
    
    # Separate gains and losses
    gains = np.where(changes > 0, changes, 0)
    losses = np.where(changes < 0, -changes, 0)
    
    # Initialize arrays
    rsi_values = np.zeros(n)
    avg_gains = np.zeros(n)
    avg_losses = np.zeros(n)
    
    # Fill initial values
    if fill_na:
        rsi_values[:period] = 50.0
    
    # First average = SMA of first 'period' gains/losses
    first_avg_gain = np.mean(gains[:period])
    first_avg_loss = np.mean(losses[:period])
    
    avg_gains[period] = first_avg_gain
    avg_losses[period] = first_avg_loss
    
    # Calculate first RSI
    if first_avg_loss == 0:
        rsi_values[period] = 100.0
    else:
        rs = first_avg_gain / first_avg_loss
        rsi_values[period] = 100 - (100 / (1 + rs))
    
    # Wilder's Smoothing for subsequent values
    for i in range(period, n - 1):
        # Wilder's formula: New Avg = (Prev Avg × (period-1) + Current) / period
        avg_gains[i + 1] = (avg_gains[i] * (period - 1) + gains[i]) / period
        avg_losses[i + 1] = (avg_losses[i] * (period - 1) + losses[i]) / period
        
        # Calculate RSI
        if avg_losses[i + 1] == 0:
            rsi_values[i + 1] = 100.0
        else:
            rs = avg_gains[i + 1] / avg_losses[i + 1]
            rsi_values[i + 1] = 100 - (100 / (1 + rs))
    
    # Clamp values to [0, 100]
    rsi_values: np.ndarray = np.clip(rsi_values, 0, 100)

    return RSIResult(
        values=rsi_values.tolist(),
        avg_gains=avg_gains.tolist(),
        avg_losses=avg_losses.tolist()
    )


def calculate_rsi(
    closes: List[float],
    period: int = 14
) -> List[float]:
    """
    Simplified RSI calculation returning only RSI values.
    
    Args:
        closes: List of closing prices
        period: RSI period (default 14)
    
    Returns:
        List of RSI values
    """
    result = calculate_wilder_rsi(closes, period)
    return result.values


def is_oversold(rsi: float, threshold: float = 30.0) -> bool:
    """Check if RSI is in oversold territory"""
    return rsi < threshold


def is_overbought(rsi: float, threshold: float = 70.0) -> bool:
    """Check if RSI is in overbought territory"""
    return rsi > threshold


def get_rsi_zone(rsi: float) -> str:
    """
    Get RSI zone classification.
    
    Returns:
        'OVERSOLD' if RSI < 30
        'OVERBOUGHT' if RSI > 70
        'NEUTRAL' otherwise
    """
    if rsi < 30:
        return "OVERSOLD"
    elif rsi > 70:
        return "OVERBOUGHT"
    return "NEUTRAL"
