"""
Pivot Point Detection - 5-bar Non-repainting Implementation

Pivot points are significant price extremes used for divergence detection.
This implementation uses a 5-bar window with 2-bar confirmation delay
to ensure signals are non-repainting.

Window Structure:
- Left 2 bars + Current bar + Right 2 bars
- High Pivot: Close[i] = max(window)
- Low Pivot: Close[i] = min(window)

Note: We wait for 2 bars after the pivot to confirm, introducing a 2-bar lag
but ensuring the signal never repaints.
"""

from typing import List, Optional
from enum import Enum
from dataclasses import dataclass
import numpy as np


class PivotType(Enum):
    """Pivot type enumeration"""
    HIGH = "HIGH"    # Local high (potential bearish divergence point)
    LOW = "LOW"      # Local low (potential bullish divergence point)


@dataclass
class PivotPoint:
    """Pivot point data structure"""
    index: int           # Index in the original data
    price: float         # Price at pivot point
    pivot_type: PivotType
    rsi: Optional[float] = None     # RSI value at pivot (for divergence)
    confirmed: bool = True          # Always True for non-repainting detection


def detect_pivots(
    closes: List[float],
    window: int = 5,
    confirm_bars: int = 2
) -> List[PivotPoint]:
    """
    Detect pivot points using a non-repainting method.
    
    A pivot is confirmed only after 'confirm_bars' bars have closed,
    ensuring the signal never repaints.
    
    Args:
        closes: List of closing prices
        window: Total window size (default 5: left 2 + current + right 2)
        confirm_bars: Number of bars to wait for confirmation (default 2)
    
    Returns:
        List of confirmed PivotPoints
    """
    if len(closes) < window:
        return []
    
    n = len(closes)
    closes_arr = np.array(closes)
    half_window = window // 2  # 2 for 5-bar window
    
    pivots = []
    
    # We can only confirm pivots up to (n - confirm_bars - 1)
    # The pivot candidate is at index i, and we need i + confirm_bars bars after
    last_confirmable = n - confirm_bars - 1
    
    for i in range(half_window, last_confirmable):
        # Get the window around current bar
        left_start = i - half_window
        right_end = i + half_window + 1
        
        window_prices = closes_arr[left_start:right_end]
        current_price = closes_arr[i]
        
        window_max = np.max(window_prices)
        window_min = np.min(window_prices)
        # Use tolerance for float comparison (0.01% of price)
        tolerance = abs(current_price) * 0.0001 if current_price != 0 else 0.0001

        # Check for High Pivot (with tolerance)
        if abs(current_price - window_max) <= tolerance:
            # Verify it's the first occurrence of max in window (tie-breaking)
            max_idx = left_start + np.argmax(window_prices)
            if max_idx == i:
                # Verify it's still a high after confirm_bars
                future_prices = closes_arr[i + 1:i + confirm_bars + 1]
                if len(future_prices) > 0 and current_price >= np.max(future_prices) - tolerance:
                    pivots.append(PivotPoint(
                        index=i,
                        price=current_price,
                        pivot_type=PivotType.HIGH
                    ))

        # Check for Low Pivot (with tolerance)
        elif abs(current_price - window_min) <= tolerance:
            # Verify it's the first occurrence of min in window (tie-breaking)
            min_idx = left_start + np.argmin(window_prices)
            if min_idx == i:
                # Verify it's still a low after confirm_bars
                future_prices = closes_arr[i + 1:i + confirm_bars + 1]
                if len(future_prices) > 0 and current_price <= np.min(future_prices) + tolerance:
                    pivots.append(PivotPoint(
                        index=i,
                        price=current_price,
                        pivot_type=PivotType.LOW
                    ))
    
    return pivots


def detect_pivots_with_rsi(
    closes: List[float],
    rsi: List[float],
    window: int = 5,
    confirm_bars: int = 2
) -> List[PivotPoint]:
    """
    Detect pivot points with RSI values attached.
    
    This is used for divergence detection where we need both price and RSI
    at each pivot point.
    
    Args:
        closes: List of closing prices
        rsi: List of RSI values (same length as closes)
        window: Total window size (default 5)
        confirm_bars: Number of bars to wait for confirmation (default 2)
    
    Returns:
        List of PivotPoints with RSI values
    """
    pivots = detect_pivots(closes, window, confirm_bars)
    
    # Attach RSI values to pivots
    for pivot in pivots:
        if pivot.index < len(rsi):
            pivot.rsi = rsi[pivot.index]
    
    return pivots


def get_recent_pivots(
    pivots: List[PivotPoint],
    pivot_type: Optional[PivotType] = None,
    count: int = 3
) -> List[PivotPoint]:
    """
    Get the most recent pivots, optionally filtered by type.
    
    Args:
        pivots: List of all pivot points
        pivot_type: Filter by type (None for all)
        count: Number of recent pivots to return
    
    Returns:
        List of recent PivotPoints
    """
    if pivot_type:
        filtered = [p for p in pivots if p.pivot_type == pivot_type]
    else:
        filtered = pivots
    
    return filtered[-count:] if len(filtered) >= count else filtered


def is_pivot_structure_valid(
    pivots: List[PivotPoint],
    for_bullish: bool = True
) -> bool:
    """
    Validate pivot structure for divergence detection.
    
    For Bullish Divergence:
    - Need 3 LOW pivots with decreasing prices (P1 > P2 > P3)
    
    For Bearish Divergence:
    - Need 3 HIGH pivots with increasing prices (P1 < P2 < P3)
    
    Args:
        pivots: List of pivot points (should be same type)
        for_bullish: True for bullish divergence check
    
    Returns:
        True if pivot structure is valid for divergence
    """
    if len(pivots) < 3:
        return False
    
    last_three = pivots[-3:]
    
    if for_bullish:
        # For bullish: need LOW pivots with decreasing prices
        if not all(p.pivot_type == PivotType.LOW for p in last_three):
            return False
        # Prices should be decreasing: P1 > P2 > P3
        return (last_three[0].price > last_three[1].price > last_three[2].price)
    else:
        # For bearish: need HIGH pivots with increasing prices
        if not all(p.pivot_type == PivotType.HIGH for p in last_three):
            return False
        # Prices should be increasing: P1 < P2 < P3
        return (last_three[0].price < last_three[1].price < last_three[2].price)
