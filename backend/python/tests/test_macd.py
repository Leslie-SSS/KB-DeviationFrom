"""Tests for MACD calculation"""

import pytest
import numpy as np
from algorithms.macd import (
    calculate_macd,
    calculate_ema,
    calculate_histogram_area,
    get_macd_signal,
    MACDResult,
)


class TestEMA:
    """Test EMA calculations"""

    def test_calculate_ema_basic(self):
        """Test basic EMA calculation"""
        prices = [i for i in range(1, 21)]  # 1 to 20
        
        ema = calculate_ema(prices, period=5)
        
        assert len(ema) == len(prices)
        # EMA should be smoother than raw prices
        # For rising prices, EMA should lag but follow

    def test_ema_smoothing(self):
        """Test that EMA smooths price data"""
        # Volatile prices
        prices = [100, 105, 95, 110, 90, 115, 85, 120]
        
        ema = calculate_ema(prices, period=5)
        
        # EMA values should exist
        assert len(ema) == len(prices)


class TestMACD:
    """Test MACD calculations"""

    def test_calculate_macd_basic(self):
        """Test basic MACD calculation"""
        # Generate enough data for MACD
        np.random.seed(42)
        prices = list(100 + np.cumsum(np.random.randn(50) * 2))
        
        result = calculate_macd(prices)
        
        assert isinstance(result, MACDResult)
        assert len(result.dif) == len(prices)
        assert len(result.dea) == len(prices)
        assert len(result.histogram) == len(prices)

    def test_macd_components_relationship(self):
        """Test that DIF - DEA = Histogram"""
        np.random.seed(42)
        prices = list(100 + np.cumsum(np.random.randn(50) * 2))
        
        result = calculate_macd(prices)
        
        # Skip initial values where MACD isn't valid
        for i in range(35, len(prices)):
            expected = result.dif[i] - result.dea[i]
            assert abs(result.histogram[i] - expected) < 0.001

    def test_insufficient_data_raises_error(self):
        """Test that insufficient data raises error"""
        prices = [100, 101, 102, 103, 104]  # Only 5 prices
        
        with pytest.raises(ValueError):
            calculate_macd(prices)


class TestHistogramArea:
    """Test histogram area calculations"""

    def test_calculate_histogram_area(self):
        """Test histogram area calculation"""
        histogram = [1, 2, 3, 2, 1, -1, -2, -3, -2, -1]
        
        area = calculate_histogram_area(histogram, 0, 5)
        
        assert area == 1 + 2 + 3 + 2 + 1  # Sum of absolute values

    def test_calculate_histogram_area_negative(self):
        """Test histogram area with negative values"""
        histogram = [-1, -2, -3, -2, -1]
        
        area = calculate_histogram_area(histogram, 0, 5)
        
        assert area == 1 + 2 + 3 + 2 + 1  # Absolute values

    def test_calculate_histogram_area_invalid_range(self):
        """Test histogram area with invalid range"""
        histogram = [1, 2, 3]
        
        area = calculate_histogram_area(histogram, -1, 5)
        
        assert area == 0.0


class TestMACDSignal:
    """Test MACD signal detection"""

    def test_bullish_signal(self):
        """Test bullish MACD signal"""
        signal = get_macd_signal(dif=1.0, dea=0.5, histogram=0.5)
        assert signal == "BULLISH"

    def test_bearish_signal(self):
        """Test bearish MACD signal"""
        signal = get_macd_signal(dif=-1.0, dea=-0.5, histogram=-0.5)
        assert signal == "BEARISH"

    def test_neutral_signal(self):
        """Test neutral MACD signal"""
        signal = get_macd_signal(dif=0.0, dea=0.0, histogram=0.0)
        assert signal == "NEUTRAL"

    def test_bullish_crossover(self):
        """Test bullish crossover detection"""
        signal = get_macd_signal(
            dif=0.5, dea=0.3, histogram=0.2,
            prev_histogram=-0.1
        )
        assert signal == "BULLISH_CROSS"

    def test_bearish_crossover(self):
        """Test bearish crossover detection"""
        signal = get_macd_signal(
            dif=-0.5, dea=-0.3, histogram=-0.2,
            prev_histogram=0.1
        )
        assert signal == "BEARISH_CROSS"


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
