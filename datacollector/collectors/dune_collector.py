import asyncio
import logging
from datetime import datetime
from typing import Dict, List, Optional

import aiohttp

logger = logging.getLogger(__name__)


class DuneCollector:
    def __init__(self, api_key: str, db):
        self.api_key = api_key
        self.db = db
        self.base_url = "https://api.dune.com/api/v1"

    async def collect_smart_money_signals(self) -> List[Dict]:
        signals = []

        try:
            wallet_query_id = "3156105"
            wallet_data = await self._execute_query(wallet_query_id)

            if wallet_data and 'result' in wallet_data:
                rows = wallet_data['result'].get('rows', [])

                for row in rows:
                    signal = self._parse_wallet_row(row)
                    if signal:
                        signals.append(signal)

            token_query_id = "3156106"
            token_data = await self._execute_query(token_query_id)

            if token_data and 'result' in token_data:
                rows = token_data['result'].get('rows', [])

                for row in rows:
                    signal = self._parse_token_row(row)
                    if signal:
                        signals.append(signal)

        except Exception as e:
            logger.error(f"Error collecting from Dune: {e}")

        return signals

    async def _execute_query(self, query_id: str) -> Optional[Dict]:
        try:
            async with aiohttp.ClientSession() as session:
                headers = {
                    "X-Dune-API-Key": self.api_key,
                    "Content-Type": "application/json"
                }

                execute_url = f"{self.base_url}/query/{query_id}/execute"
                async with session.post(execute_url, headers=headers, json={}) as resp:
                    if resp.status != 200:
                        logger.error(f"Dune execute failed: {resp.status}")
                        return None

                    execute_result = await resp.json()
                    execution_id = execute_result.get('execution_id')

                    if not execution_id:
                        return None

                    status_url = f"{self.base_url}/execution/{execution_id}/status"
                    max_retries = 30

                    for _ in range(max_retries):
                        await asyncio.sleep(2)

                        async with session.get(status_url, headers=headers) as status_resp:
                            if status_resp.status == 200:
                                status_data = await status_resp.json()
                                state = status_data.get('state')

                                if state == "QUERY_STATE_COMPLETED":
                                    break
                                elif state == "QUERY_STATE_FAILED":
                                    logger.error("Dune query failed")
                                    return None

                    results_url = f"{self.base_url}/execution/{execution_id}/results"
                    async with session.get(results_url, headers=headers) as results_resp:
                        if results_resp.status == 200:
                            return await results_resp.json()

        except Exception as e:
            logger.error(f"Error executing Dune query: {e}")

        return None

    def _parse_wallet_row(self, row: Dict) -> Optional[Dict]:
        try:
            return {
                "token_address": row.get('token_address', ''),
                "token_symbol": row.get('token_symbol', 'Unknown'),
                "chain": row.get('chain', 'ethereum'),
                "source": "dune_smart_money",
                "signal_type": 1,
                "price_entry": float(row.get('entry_price', 0)),
                "price_current": float(row.get('current_price', 0)),
                "price_peak": float(row.get('max_price', 0)),
                "price_low": float(row.get('min_price', 0)),
                "timestamp": int(datetime.utcnow().timestamp()),
                "status": 1,
                "wallet_ids": [row.get('wallet_address', '')],
                "metadata": {
                    "wallet_address": row.get('wallet_address', ''),
                    "amount": row.get('amount', 0),
                    "tx_hash": row.get('tx_hash', ''),
                }
            }
        except Exception as e:
            logger.error(f"Error parsing wallet row: {e}")
            return None

    def _parse_token_row(self, row: Dict) -> Optional[Dict]:
        try:
            return {
                "token_address": row.get('contract_address', ''),
                "token_symbol": row.get('symbol', 'Unknown'),
                "chain": row.get('chain', 'ethereum'),
                "source": "dune_token_launch",
                "signal_type": 0,
                "price_entry": float(row.get('launch_price', 0)),
                "price_current": float(row.get('current_price', 0)),
                "price_peak": float(row.get('peak_price', 0)),
                "price_low": float(row.get('low_price', 0)),
                "timestamp": int(datetime.utcnow().timestamp()),
                "status": 1,
                "wallet_ids": row.get('top_holders', []),
                "metadata": {
                    "liquidity": row.get('liquidity', 0),
                    "volume_24h": row.get('volume_24h', 0),
                    "holders": row.get('holder_count', 0),
                }
            }
        except Exception as e:
            logger.error(f"Error parsing token row: {e}")
            return None

    async def get_wallet_transactions(self, wallet_address: str, chain: str = "ethereum") -> List[Dict]:
        transactions = []

        try:
            query_id = "3156107"
            params = {
                "wallet_address": wallet_address,
                "chain": chain
            }

            data = await self._execute_query_with_params(query_id, params)

            if data and 'result' in data:
                rows = data['result'].get('rows', [])

                for row in rows:
                    tx = {
                        "tx_hash": row.get('tx_hash', ''),
                        "token_address": row.get('token_address', ''),
                        "token_symbol": row.get('token_symbol', ''),
                        "type": row.get('type', 'buy'),
                        "amount": float(row.get('amount', 0)),
                        "price": float(row.get('price', 0)),
                        "timestamp": int(row.get('block_time', datetime.utcnow().timestamp())),
                        "chain": chain
                    }
                    transactions.append(tx)

        except Exception as e:
            logger.error(f"Error getting wallet transactions: {e}")

        return transactions

    async def _execute_query_with_params(self, query_id: str, params: Dict) -> Optional[Dict]:
        try:
            async with aiohttp.ClientSession() as session:
                headers = {
                    "X-Dune-API-Key": self.api_key,
                    "Content-Type": "application/json"
                }

                execute_url = f"{self.base_url}/query/{query_id}/execute"
                async with session.post(execute_url, headers=headers, json={"query_parameters": params}) as resp:
                    if resp.status != 200:
                        return None

                    execute_result = await resp.json()
                    execution_id = execute_result.get('execution_id')

                    if not execution_id:
                        return None

                    await asyncio.sleep(5)

                    results_url = f"{self.base_url}/execution/{execution_id}/results"
                    async with session.get(results_url, headers=headers) as results_resp:
                        if results_resp.status == 200:
                            return await results_resp.json()

        except Exception as e:
            logger.error(f"Error executing query with params: {e}")

        return None
