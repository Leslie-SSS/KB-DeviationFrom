"""
Structured Logging Configuration using structlog

Provides JSON-formatted logging for production and human-readable output for development.
"""

import logging
import sys
import os
import structlog
from typing import Optional


def configure_logging(level: Optional[str] = None, json_format: Optional[bool] = None) -> None:
    """
    Configure structlog for the application.

    Args:
        level: Log level (DEBUG, INFO, WARNING, ERROR).
               Defaults to environment variable LOG_LEVEL or INFO.
        json_format: If True, output JSON format.
                     Defaults to True in production, False in development.
    """
    # Determine log level
    if level is None:
        level = os.environ.get('LOG_LEVEL', 'INFO').upper()

    # Determine output format
    if json_format is None:
        env = os.environ.get('GOENV', 'development')
        json_format = env == 'production'

    # Configure standard library logging to stderr (not stdout!)
    # This ensures logs don't interfere with JSON stdout communication
    logging.basicConfig(
        format="%(message)s",
        stream=sys.stderr,
        level=getattr(logging, level),
    )

    # Configure structlog processors
    shared_processors = [
        structlog.contextvars.merge_contextvars,
        structlog.stdlib.add_log_level,
        structlog.stdlib.add_logger_name,
        structlog.processors.TimeStamper(fmt="iso"),
        structlog.processors.StackInfoRenderer(),
        structlog.processors.UnicodeDecoder(),
    ]

    if json_format:
        # Production/Loop mode: JSON format, no colors
        processors = shared_processors + [
            structlog.processors.format_exc_info,
            structlog.processors.JSONRenderer(),
        ]
    else:
        # Development: Human-readable console output (no colors for clean output)
        processors = shared_processors + [
            structlog.dev.ConsoleRenderer(colors=False),
        ]

    structlog.configure(
        processors=processors,
        wrapper_class=structlog.stdlib.BoundLogger,
        context_class=dict,
        logger_factory=structlog.stdlib.LoggerFactory(),
        cache_logger_on_first_use=True,
    )


def get_logger(name: Optional[str] = None) -> structlog.stdlib.BoundLogger:
    """
    Get a configured logger instance.
    
    Args:
        name: Logger name (typically __name__)
    
    Returns:
        Configured structlog logger
    """
    return structlog.get_logger(name)


# Example usage
if __name__ == '__main__':
    configure_logging(level='DEBUG', json_format=False)
    
    log = get_logger(__name__)
    
    log.debug("Debug message", extra_field="value")
    log.info("Info message", symbol="BTCUSDT", rsi=25.5)
    log.warning("Warning message", condition="oversold")
    log.error("Error message", error_code=10001)
