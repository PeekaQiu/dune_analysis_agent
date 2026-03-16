import json
import logging
from datetime import datetime
from typing import Dict, List, Optional

import redis

logger = logging.getLogger(__name__)


class SignalProcessor:
    def __init__(self, db, redis_addr: str = "localhost:6379"):
        self.db = db
        self.redis_client = redis.Redis.from_url(f"redis://{redis_addr}", decode_responses=True)

    async def process_signal(self, signal: Dict) -> bool:
        try:
            token_address = signal.get("token_address", "")

            if token_address:
                existing = await self.db.signals.find_one({"token_address": token_address})

                if existing:
                    update_data = {
                        "price_current": signal.get("price_current", existing.get("price_current", 0)),
                        "status": signal.get("status", existing.get("status", 0)),
                        "update_at": datetime.utcnow(),
                    }

                    if signal.get("price_peak", 0) > existing.get("price_peak", 0):
                        update_data["price_peak"] = signal["price_peak"]

                    if signal.get("price_low", float('inf')) < existing.get("price_low", float('inf')):
                        update_data["price_low"] = signal["price_low"]

                    if signal.get("kol_ids"):
                        existing_kols = set(existing.get("kol_ids", []))
                        new_kols = set(signal.get("kol_ids", []))
                        update_data["kol_ids"] = list(existing_kols | new_kols)

                    if signal.get("wallet_ids"):
                        existing_wallets = set(existing.get("wallet_ids", []))
                        new_wallets = set(signal.get("wallet_ids", []))
                        update_data["wallet_ids"] = list(existing_wallets | new_wallets)

                    await self.db.signals.update_one(
                        {"_id": existing["_id"]},
                        {"$set": update_data}
                    )

                    logger.info(f"Updated existing signal: {token_address}")
                    return True

            signal["create_at"] = datetime.utcnow()
            signal["update_at"] = datetime.utcnow()

            result = await self.db.signals.insert_one(signal)
            signal_id = str(result.inserted_id)

            await self._update_signal_kol_relations(signal_id, signal)

            logger.info(f"Created new signal: {signal.get('token_symbol', 'Unknown')} ({token_address})")
            return True

        except Exception as e:
            logger.error(f"Error processing signal: {e}")
            return False

    async def _update_signal_kol_relations(self, signal_id: str, signal: Dict):
        try:
            kol_ids = signal.get("kol_ids", [])

            for kol_id in kol_ids:
                kol = await self.db.kols.find_one({"_id": kol_id})

                if kol:
                    price_change = 0
                    if signal.get("price_entry", 0) > 0:
                        price_change = (signal.get("price_current", 0) - signal["price_entry"]) / signal["price_entry"] * 100

                    confidence = kol.get("success_rate", 0) * 0.4 + max(0, price_change) * 0.3

                    relation_key = f"signal_kol_relations:{signal_id}:{kol_id}"
                    relation_data = {
                        "signalId": signal_id,
                        "kolId": kol_id,
                        "kolHandle": kol.get("handle", ""),
                        "tokenAddress": signal.get("token_address", ""),
                        "tokenSymbol": signal.get("token_symbol", ""),
                        "signalReturn": price_change,
                        "kolSuccessRate": kol.get("success_rate", 0),
                        "kolAvgReturn": kol.get("avg_return", 0),
                        "confidence": confidence,
                        "timestamp": signal.get("timestamp", int(datetime.utcnow().timestamp())),
                        "createAt": datetime.utcnow().isoformat()
                    }

                    self.redis_client.setex(
                        relation_key,
                        30 * 24 * 3600,
                        json.dumps(relation_data)
                    )

                    score_key = f"signal_kol_relations:score:{signal_id}"
                    self.redis_client.zadd(score_key, {kol_id: confidence})

        except Exception as e:
            logger.error(f"Error updating signal-KOL relations: {e}")

    async def update_signal_kol_relations(self):
        try:
            signals = await self.db.signals.find({}).to_list(length=1000)

            for signal in signals:
                signal_id = str(signal["_id"])
                await self._update_signal_kol_relations(signal_id, signal)

            logger.info(f"Updated signal-KOL relations for {len(signals)} signals")

        except Exception as e:
            logger.error(f"Error in batch updating signal-KOL relations: {e}")

    async def close_signal(self, signal_id: str, final_price: float, reason: str = "manual"):
        try:
            signal = await self.db.signals.find_one({"_id": signal_id})

            if not signal:
                return False

            price_change = 0
            if signal.get("price_entry", 0) > 0:
                price_change = (final_price - signal["price_entry"]) / signal["price_entry"] * 100

            update_data = {
                "price_current": final_price,
                "status": 2,
                "update_at": datetime.utcnow(),
                "metadata.final_return": price_change,
                "metadata.close_reason": reason,
                "metadata.closed_at": int(datetime.utcnow().timestamp())
            }

            await self.db.signals.update_one(
                {"_id": signal_id},
                {"$set": update_data}
            )

            logger.info(f"Closed signal {signal_id} with price {final_price}, return: {price_change:.2f}%")

            return True

        except Exception as e:
            logger.error(f"Error closing signal: {e}")
            return False

    async def get_signals_by_kol(self, kol_id: str, status: Optional[int] = None) -> List[Dict]:
        try:
            query = {"kol_ids": kol_id}

            if status is not None:
                query["status"] = status

            signals = await self.db.signals.find(query).sort("timestamp", -1).to_list(length=100)
            return signals

        except Exception as e:
            logger.error(f"Error getting signals by KOL: {e}")
            return []

    async def get_signals_by_wallet(self, wallet_id: str, status: Optional[int] = None) -> List[Dict]:
        try:
            query = {"wallet_ids": wallet_id}

            if status is not None:
                query["status"] = status

            signals = await self.db.signals.find(query).sort("timestamp", -1).to_list(length=100)
            return signals

        except Exception as e:
            logger.error(f"Error getting signals by wallet: {e}")
            return []
