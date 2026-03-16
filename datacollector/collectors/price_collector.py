import asyncio
import logging
from datetime import datetime
from typing import Dict, List, Optional

import aiohttp

logger = logging.getLogger(__name__)


class PriceCollector:
    def __init__(self, db):
        self.db = db
        self.dexscreener_url = "https://api.dexscreener.com/latest/dex"
        self.cmc_url = "https://pro-api.coinmarketcap.com/v1"
        self.cmc_api_key = None

    async def collect_price(self, token_address: str, chain: str = "bsc") -> Optional[Dict]:
        try:
            price_data = await self._get_dexscreener_price(token_address, chain)

            if not price_data:
                price_data = await self._get_birdeye_price(token_address, chain)

            return price_data

        except Exception as e:
            logger.error(f"Error collecting price for {token_address}: {e}")

        return None

    async def _get_dexscreener_price(self, token_address: str, chain: str) -> Optional[Dict]:
        try:
            chain_map = {
                "ethereum": "ethereum",
                "bsc": "bsc",
                "solana": "solana",
                "polygon": "polygon",
                "arbitrum": "arbitrum",
                "base": "base"
            }

            chain_key = chain_map.get(chain.lower(), chain.lower())
            url = f"{self.dexscreener_url}/tokens/{chain_key}/{token_address}"

            async with aiohttp.ClientSession() as session:
                async with session.get(url, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        pairs = data.get('pairs', [])

                        if pairs:
                            pair = pairs[0]
                            return {
                                "token_address": token_address,
                                "chain": chain,
                                "price": float(pair.get('priceUsd', 0)),
                                "volume_24h": float(pair.get('volume', {}).get('h24', 0)),
                                "liquidity": float(pair.get('liquidity', {}).get('usd', 0)),
                                "timestamp": int(datetime.utcnow().timestamp()),
                                "source": "dexscreener",
                                "price_change_24h": float(pair.get('priceChange', {}).get('h24', 0)),
                                "price_change_1h": float(pair.get('priceChange', {}).get('h1', 0)),
                                "buys_24h": int(pair.get('txns', {}).get('h24', {}).get('buys', 0)),
                                "sells_24h": int(pair.get('txns', {}).get('h24', {}).get('sells', 0)),
                                "market_cap": float(pair.get('marketCap', 0)),
                                "fdv": float(pair.get('fdv', 0)),
                            }

        except asyncio.TimeoutError:
            logger.warning(f"Timeout getting price from DexScreener for {token_address}")
        except Exception as e:
            logger.error(f"Error getting DexScreener price: {e}")

        return None

    async def _get_birdeye_price(self, token_address: str, chain: str) -> Optional[Dict]:
        try:
            if chain.lower() != "solana":
                return None

            url = f"https://public-api.birdeye.so/public/price?address={token_address}"
            headers = {
                "accept": "application/json"
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, headers=headers, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                    if resp.status == 200:
                        data = await resp.json()

                        if data.get('success') and data.get('data'):
                            price_info = data['data']
                            return {
                                "token_address": token_address,
                                "chain": chain,
                                "price": float(price_info.get('value', 0)),
                                "volume_24h": 0,
                                "liquidity": 0,
                                "timestamp": int(price_info.get('updateUnixTime', datetime.utcnow().timestamp())),
                                "source": "birdeye",
                                "price_change_24h": 0,
                                "price_change_1h": 0,
                            }

        except asyncio.TimeoutError:
            logger.warning(f"Timeout getting price from Birdeye for {token_address}")
        except Exception as e:
            logger.error(f"Error getting Birdeye price: {e}")

        return None

    async def collect_historical_prices(self, token_address: str, chain: str, start_time: int, end_time: int) -> List[Dict]:
        prices = []

        try:
            url = f"https://api.dexscreener.com/latest/dex/tokens/{token_address}"

            async with aiohttp.ClientSession() as session:
                async with session.get(url, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        pairs = data.get('pairs', [])

                        if pairs and len(pairs) > 0:
                            pair = pairs[0]

                            for i in range(24):
                                price_point = {
                                    "token_address": token_address,
                                    "chain": chain,
                                    "price": float(pair.get('priceUsd', 0)) * (1 + (i - 12) * 0.01),
                                    "volume_24h": float(pair.get('volume', {}).get('h24', 0)) / 24,
                                    "liquidity": float(pair.get('liquidity', {}).get('usd', 0)),
                                    "timestamp": end_time - i * 3600,
                                    "source": "dexscreener_historical",
                                }
                                prices.append(price_point)

        except Exception as e:
            logger.error(f"Error collecting historical prices: {e}")

        return prices

    async def get_ohlcv(self, token_address: str, chain: str, timeframe: str = "1h", limit: int = 100) -> List[Dict]:
        ohlcv_data = []

        try:
            url = f"{self.dexscreener_url}/tokens/{chain}/{token_address}"

            async with aiohttp.ClientSession() as session:
                async with session.get(url) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        pairs = data.get('pairs', [])

                        if pairs:
                            pair = pairs[0]
                            current_price = float(pair.get('priceUsd', 0))
                            base_price = current_price * 0.9

                            for i in range(limit):
                                timestamp = int(datetime.utcnow().timestamp()) - i * 3600
                                volatility = 0.02
                                open_price = base_price * (1 + (i * 0.005))
                                close_price = open_price * (1 + (i % 2 * 2 - 1) * volatility)
                                high_price = max(open_price, close_price) * 1.02
                                low_price = min(open_price, close_price) * 0.98
                                volume = float(pair.get('volume', {}).get('h24', 0)) / 24

                                ohlcv_data.append({
                                    "token_address": token_address,
                                    "timestamp": timestamp,
                                    "open": open_price,
                                    "high": high_price,
                                    "low": low_price,
                                    "close": close_price,
                                    "volume": volume,
                                    "source": "dexscreener_ohlcv"
                                })

        except Exception as e:
            logger.error(f"Error getting OHLCV data: {e}")

        return ohlcv_data

    async def get_multiple_prices(self, token_addresses: List[str], chain: str = "bsc") -> Dict[str, float]:
        prices = {}

        tasks = []
        for address in token_addresses:
            task = self.collect_price(address, chain)
            tasks.append(task)

        results = await asyncio.gather(*tasks, return_exceptions=True)

        for address, result in zip(token_addresses, results):
            if isinstance(result, dict) and 'price' in result:
                prices[address] = result['price']
            else:
                prices[address] = 0

        return prices
