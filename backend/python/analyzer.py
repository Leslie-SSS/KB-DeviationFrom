#!/usr/bin/env python3
"""
KbDeviationFrom Analyzer - Main Entry Point

This module provides a JSON-based CLI interface for the technical analysis algorithms.
It communicates via stdin/stdout using JSON, making it easy to integrate with Go.

Usage:
    echo '{"command": "analyze", ...}' | python -m analyzer
    python analyzer.py --input '{"command": "analyze", ...}'
    python analyzer.py --help

Commands:
    analyze     - Full analysis (RSI, MACD, Pivots, Divergence, Scoring)
    rsi         - Calculate RSI only
    macd        - Calculate MACD only
    pivots      - Detect pivot points
    divergence  - Detect divergence
    score       - Calculate signal score
    health      - Health check
"""

import sys
import json
import argparse
import structlog
from typing import Dict, Any, List
from dataclasses import dataclass, asdict

from algorithms import (
    calculate_wilder_rsi,
    calculate_macd,
    detect_pivots_with_rsi,
    detect_divergence,
    calculate_signal_score,
    PivotType,
)
from logging_config import configure_logging


# Configure logging
configure_logging()
logger = structlog.get_logger()


@dataclass
class KlineData:
    """K-line (candlestick) data"""
    time: int
    open: float
    high: float
    low: float
    close: float
    volume: float


def parse_klines(klines_data: List[Dict]) -> List[KlineData]:
    """Parse kline data from JSON"""
    return [KlineData(**k) for k in klines_data]


def analyze_command(params: Dict[str, Any]) -> Dict[str, Any]:
    """
    Perform full technical analysis on kline data.

    Expected params:
        klines or data: List of kline objects
        interval: Time interval (1h, 4h, 1d)
        symbol: Trading symbol

    Returns:
        Complete analysis result including RSI, MACD, pivots, divergence, score
    """
    try:
        # Support both 'klines' and 'data' keys for flexibility
        klines_data = params.get('klines') or params.get('data', [])
        symbol = params.get('symbol', 'UNKNOWN')
        interval = params.get('interval', '1h')
        
        if not klines_data:
            return error_response("No kline data provided")
        
        # Parse klines
        klines = parse_klines(klines_data)
        
        # Extract close prices
        closes = [k.close for k in klines]
        
        # Calculate RSI
        rsi_result = calculate_wilder_rsi(closes, period=14)
        rsi_values = rsi_result.values
        
        # Calculate MACD
        macd_result = calculate_macd(closes)
        
        # Detect pivots with RSI
        low_pivots = detect_pivots_with_rsi(
            closes, rsi_values,
            window=5, confirm_bars=2
        )
        
        # For high pivots, we need to detect on inverse
        high_pivots = detect_pivots_with_rsi(
            [-c for c in closes], [-r for r in rsi_values],
            window=5, confirm_bars=2
        )
        # Convert back to correct values
        for p in high_pivots:
            p.price = -p.price
            p.rsi = -p.rsi if p.rsi else None
            p.pivot_type = PivotType.HIGH
        
        # Detect divergence
        divergence = detect_divergence(
            closes=closes,
            rsi=rsi_values,
            histogram=macd_result.histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )
        
        # Calculate signal score
        latest_rsi = rsi_values[-1] if rsi_values else 50
        latest_histogram = macd_result.histogram[-1] if macd_result.histogram else 0
        
        score_result = calculate_signal_score(
            rsi=latest_rsi,
            divergence=divergence,
            macd_histogram=latest_histogram
        )
        
        # Build response
        indicators = []
        for i, k in enumerate(klines):
            indicators.append({
                'time': k.time,
                'rsi': rsi_values[i] if i < len(rsi_values) else None,
                'macd': macd_result.dif[i] if i < len(macd_result.dif) else None,
                'macdSignal': macd_result.dea[i] if i < len(macd_result.dea) else None,
                'macdHistogram': macd_result.histogram[i] if i < len(macd_result.histogram) else None,
            })
        
        divergences = []
        if divergence and divergence.detected:
            divergences.append({
                'time': klines[divergence.pivot_indices[-1]].time if divergence.pivot_indices else klines[-1].time,
                'type': divergence.divergence_type.value if divergence.divergence_type else 'UNKNOWN',
                'wave': divergence.wave,
                'priceLevel': divergence.price_level,
                'rsiLevel': divergence.rsi_level,
                'strength': divergence.strength,
            })
        
        return success_response({
            'symbol': symbol,
            'interval': interval,
            'candles': [asdict(k) for k in klines],
            'indicators': indicators,
            'divergences': divergences,
            'quadrantPoint': {
                'id': f"{symbol}_{interval}",
                'symbol': symbol,
                'interval': interval,
                'rsi': latest_rsi,
                'score': score_result.score,
                'zone': score_result.zone.value,
                'price': closes[-1],
                'direction': score_result.direction,
                'divergenceStrength': divergence.strength if divergence else 0,
            }
        })
        
    except Exception as e:
        logger.error("Analysis failed", error=str(e))
        return error_response(f"Analysis failed: {str(e)}")


def rsi_command(params: Dict[str, Any]) -> Dict[str, Any]:
    """Calculate RSI only"""
    try:
        closes = params.get('closes', [])
        period = params.get('period', 14)
        
        if not closes:
            return error_response("No close prices provided")
        
        result = calculate_wilder_rsi(closes, period)
        
        return success_response({
            'values': result.values,
            'avgGains': result.avg_gains,
            'avgLosses': result.avg_losses,
        })
        
    except Exception as e:
        return error_response(f"RSI calculation failed: {str(e)}")


def macd_command(params: Dict[str, Any]) -> Dict[str, Any]:
    """Calculate MACD only"""
    try:
        closes = params.get('closes', [])
        fast_period = params.get('fastPeriod', 12)
        slow_period = params.get('slowPeriod', 26)
        signal_period = params.get('signalPeriod', 9)
        
        if not closes:
            return error_response("No close prices provided")
        
        result = calculate_macd(closes, fast_period, slow_period, signal_period)
        
        return success_response({
            'dif': result.dif,
            'dea': result.dea,
            'histogram': result.histogram,
            'ema12': result.ema12,
            'ema26': result.ema26,
        })
        
    except Exception as e:
        return error_response(f"MACD calculation failed: {str(e)}")


def score_command(params: Dict[str, Any]) -> Dict[str, Any]:
    """Calculate signal score"""
    try:
        rsi = params.get('rsi', 50)
        divergence_strength = params.get('divergenceStrength', 0)
        macd_histogram = params.get('macdHistogram', 0)
        
        # Create a mock divergence result if strength is provided
        from algorithms.divergence import DivergenceResult, DivergenceType
        divergence = None
        if divergence_strength > 0:
            divergence = DivergenceResult(
                detected=True,
                divergence_type=DivergenceType.BULLISH if rsi < 50 else DivergenceType.BEARISH,
                wave=1,
                strength=divergence_strength,
                price_level=0,
                rsi_level=rsi,
                conditions=[],
                pivot_indices=[]
            )
        
        result = calculate_signal_score(rsi, divergence, macd_histogram)
        
        return success_response({
            'score': result.score,
            'zone': result.zone.value,
            'direction': result.direction,
            'rsiDeviation': result.rsi_deviation,
            'divergenceBonus': result.divergence_bonus,
            'macdBonus': result.macd_bonus,
        })
        
    except Exception as e:
        return error_response(f"Score calculation failed: {str(e)}")


def health_command(params: Dict[str, Any]) -> Dict[str, Any]:
    """Health check"""
    return success_response({
        'status': 'healthy',
        'version': '1.0.0',
        'algorithms': ['rsi', 'macd', 'pivot', 'divergence', 'scoring'],
    })


def success_response(data: Any) -> Dict[str, Any]:
    """Create a success response"""
    return {
        'code': 0,
        'message': 'success',
        'data': data,
    }


def error_response(message: str, code: int = 1) -> Dict[str, Any]:
    """Create an error response"""
    return {
        'code': code,
        'message': message,
        'data': None,
    }


COMMAND_HANDLERS = {
    'analyze': analyze_command,
    'rsi': rsi_command,
    'macd': macd_command,
    'score': score_command,
    'health': health_command,
}


def process_request(request: Dict[str, Any]) -> Dict[str, Any]:
    """Process a JSON request and return response"""
    command = request.get('command', 'health')
    params = request.get('params', request)  # Support flat params
    
    handler = COMMAND_HANDLERS.get(command)
    if not handler:
        return error_response(f"Unknown command: {command}")
    
    return handler(params)


def main():
    """Main entry point"""
    parser = argparse.ArgumentParser(description='KbDeviationFrom Analyzer')
    parser.add_argument('--input', '-i', type=str, help='JSON input')
    parser.add_argument('--file', '-f', type=str, help='Input file')
    parser.add_argument('--pretty', '-p', action='store_true', help='Pretty output')
    parser.add_argument('--loop', '-l', action='store_true', help='Run in loop mode (read from stdin continuously)')
    args = parser.parse_args()

    if args.loop:
        # Loop mode: continuously read from stdin
        run_loop_mode(args.pretty)
        return

    # Single-shot mode
    # Read input
    if args.input:
        input_str = args.input
    elif args.file:
        with open(args.file, 'r') as f:
            input_str = f.read()
    else:
        # Read from stdin
        input_str = sys.stdin.read()

    # Parse request
    try:
        if input_str.strip():
            request = json.loads(input_str)
        else:
            request = {'command': 'health'}
    except json.JSONDecodeError as e:
        response = error_response(f"Invalid JSON: {str(e)}")
        print(json.dumps(response, indent=2 if args.pretty else None))
        sys.exit(1)

    # Process request
    response = process_request(request)

    # Output response
    output = json.dumps(response, indent=2 if args.pretty else None, default=str)
    print(output)


def run_loop_mode(pretty: bool = False):
    """Run in loop mode, continuously reading from stdin"""
    # Reconfigure logging to stderr (not stdout!)
    configure_logging(json_format=True)

    # Ensure stdout is line-buffered
    sys.stdout.reconfigure(line_buffering=True)

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue

        try:
            request = json.loads(line)
        except json.JSONDecodeError as e:
            response = error_response(f"Invalid JSON: {str(e)}")
            print(json.dumps(response, indent=2 if pretty else None, default=str))
            sys.stdout.flush()
            continue

        # Process request
        response = process_request(request)

        # Output response
        output = json.dumps(response, indent=2 if pretty else None, default=str)
        print(output)
        sys.stdout.flush()


if __name__ == '__main__':
    main()
