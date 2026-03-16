import asyncio
import logging
from datetime import datetime
from typing import Dict, List, Optional

import aiohttp

logger = logging.getLogger(__name__)


class FourMemeCollector:
    def __init__(self, db):
        self.db = db
        self.base_url = "https://api.four.meme/v1"

    async def collect(self) -> List[Dict]:
        signals = []

        try:
            new_tokens = await self._get_new_tokens()
            for token in new_tokens:
                signal = self._parse_token(token)
                if signal:
                    signals.append(signal)

            trending = await self._get_trending_tokens()
            for token in trending:
                signal = self._parse_token(token)
                if signal:
                    signal["source"] = "four_meme_trending"
                    signals.append(signal)

            graduated = await self._get_graduated_tokens()
            for token in graduated:
                signal = self._parse_token(token)
                if signal:
                    signal["source"] = "four_meme_graduated"
                    signal["status"] = 1
                    signals.append(signal)

        except Exception as e:
            logger.error(f"Error collecting from Four Meme: {e}")

        return signals

    async def _get_new_tokens(self) -> List[Dict]:
        try:
            url = f"{self.base_url}/tokens/new"
            params = {
                "limit": 50,
                "offset": 0
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', [])
                    else:
                        logger.warning(f"Four Meme new tokens API returned {resp.status}")

        except Exception as e:
            logger.error(f"Error getting new tokens: {e}")

        return []

    async def _get_trending_tokens(self) -> List[Dict]:
        try:
            url = f"{self.base_url}/tokens/trending"
            params = {
                "timeframe": "24h",
                "limit": 50
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', [])
                    else:
                        logger.warning(f"Four Meme trending API returned {resp.status}")

        except Exception as e:
            logger.error(f"Error getting trending tokens: {e}")

        return []

    async def _get_graduated_tokens(self) -> List[Dict]:
        try:
            url = f"{self.base_url}/tokens/graduated"
            params = {
                "limit": 50,
                "offset": 0
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', [])
                    else:
                        logger.warning(f"Four Meme graduated API returned {resp.status}")

        except Exception as e:
            logger.error(f"Error getting graduated tokens: {e}")

        return []

    async def get_token_detail(self, token_address: str) -> Optional[Dict]:
        try:
            url = f"{self.base_url}/token/{token_address}"

            async with aiohttp.ClientSession() as session:
                async with session.get(url) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', {})

        except Exception as e:
            logger.error(f"Error getting token detail: {e}")

        return None

    def _parse_token(self, token: Dict) -> Optional[Dict]:
        try:
            token_address = token.get('address', '') or token.get('contract_address', '')
            if not token_address:
                return None

            created_at = token.get('created_at', datetime.utcnow().timestamp())
            if isinstance(created_at, str):
                try:
                    created_at = int(datetime.fromisoformat(created_at.replace('Z', '+00:00')).timestamp())
                except:
                    created_at = int(datetime.utcnow().timestamp())

            return {
                "token_address": token_address,
                "token_symbol": token.get('symbol', token.get('token_symbol', 'Unknown')),
                "chain": token.get('chain', 'bsc'),
                "source": "four_meme",
                "signal_type": 0,
                "price_entry": float(token.get('price', token.get('launch_price', 0))),
                "price_current": float(token.get('price', 0)),
                "price_peak": float(token.get('ath', token.get('max_price', token.get('price', 0)))),
                "price_low": float(token.get('atl', token.get('min_price', token.get('price', 0)))),
                "timestamp": created_at,
                "status": 0 if token.get('graduated') == False else 1,
                "metadata": {
                    "name": token.get('name', ''),
                    "liquidity": float(token.get('liquidity', 0)),
                    "volume_24h": float(token.get('volume_24h', token.get('volume', 0))),
                    "market_cap": float(token.get('market_cap', 0)),
                    "holders": int(token.get('holders_count', token.get('holders', 0))),
                    "graduated": token.get('graduated', False),
                    "creator_address": token.get('creator_address', ''),
                    "bonding_curve_progress": token.get('bonding_curve_progress', 0),
                }
            }

        except Exception as e:
            logger.error(f"Error parsing token: {e}")
            return None

    async def get_holder_distribution(self, token_address: str) -> List[Dict]:
        try:
            url = f"{self.base_url}/token/{token_address}/holders"

            async with aiohttp.ClientSession() as session:
                async with session.get(url) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        holders = data.get('data', [])

                        wallets = []
                        for holder in holders[:20]:
                            wallet = {
                                "address": holder.get('address', ''),
                                "balance": float(holder.get('balance', 0)),
                                "percentage": float(holder.get('percentage', 0)),
                                "type": "whale" if float(holder.get('percentage', 0)) > 5 else "holder"
                            }
                            wallets.append(wallet)

                        return wallets

        except Exception as e:
            logger.error(f"Error getting holder distribution: {e}")

        return []

    async def get_token_trades(self, token_address: str, limit: int = 100) -> List[Dict]:
        try:
            url = f"{self.base_url}/token/{token_address}/trades"
            params = {"limit": limit}

            async with aiohttp.ClientSession() as session:
                async with session.get(url, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', [])

        except Exception as e:
            logger.error(f"Error getting token trades: {e}")

        return []
