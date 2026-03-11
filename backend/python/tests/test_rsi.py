"""Tests for RSI calculation"""

import pytest
import numpy as np
from algorithms.rsi import (
    calculate_rsi,
    calculate_wilder_rsi,
    is_oversold,
    is_overbought,
    get_rsi_zone,
    RSIResult,
)


class TestRSI:
    """Test RSI calculations"""

    def test_calculate_wilder_rsi_basic(self):
        """Test basic RSI calculation"""
        # Generate sample price data
        prices = [
            44.34, 44.09, 44.15, 43.61, 44.33, 44.83, 45.10, 45.42,
            45.84, 46.08, 45.89, 46.03, 45.61, 46.28, 46.28, 46.00,
            46.03, 46.41, 46.22, 45.64, 46.21, 46.25, 45.71, 46.45,
            45.78, 45.35, 44.03, 44.18, 44.22, 44.57, 43.42, 42.66,
        ]
        
        result = calculate_wilder_rsi(prices, period=14)
        
        assert isinstance(result, RSIResult)
        assert len(result.values) == len(prices)
        assert all(0 <= v <= 100 for v in result.values[14:])  # Valid RSI after warmup
        
    def test_calculate_rsi_simple(self):
        """Test simplified RSI function"""
        prices = [100 + i * 0.5 for i in range(30)]  # Rising prices
        
        rsi_values = calculate_rsi(prices, period=14)
        
        assert len(rsi_values) == len(prices)
        # RSI should be high for rising prices
        assert rsi_values[-1] > 50

    def test_is_oversold(self):
        """Test oversold detection"""
        assert is_oversold(25.0) == True
        assert is_oversold(30.0) == False
        assert is_oversold(35.0) == False

    def test_is_overbought(self):
        """Test overbought detection"""
        assert is_overbought(75.0) == True
        assert is_overbought(70.0) == False
        assert is_overbought(65.0) == False

    def test_get_rsi_zone(self):
        """Test RSI zone classification"""
        assert get_rsi_zone(25.0) == "OVERSOLD"
        assert get_rsi_zone(50.0) == "NEUTRAL"
        assert get_rsi_zone(75.0) == "OVERBOUGHT"

    def test_rsi_falling_prices(self):
        """Test RSI with falling prices"""
        prices = [100 - i * 0.5 for i in range(30)]  # Falling prices
        
        rsi_values = calculate_rsi(prices, period=14)
        
        # RSI should be low for falling prices
        assert rsi_values[-1] < 50

    def test_insufficient_data_raises_error(self):
        """Test that insufficient data raises error"""
        prices = [100, 101, 102]  # Only 3 prices
        
        with pytest.raises(ValueError):
            calculate_wilder_rsi(prices, period=14)


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
