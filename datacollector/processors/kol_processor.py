import json
import logging
from datetime import datetime
from typing import Dict, List, Optional

import redis

logger = logging.getLogger(__name__)


class KOLProcessor:
    def __init__(self, db, redis_addr: str = "localhost:6379"):
        self.db = db
        self.redis_client = redis.Redis.from_url(f"redis://{redis_addr}", decode_responses=True)

    async def analyze_kol(self, kol: Dict) -> bool:
        try:
            kol_id = str(kol.get("_id", ""))
            if not kol_id:
                return False

            signals = await self.db.signals.find({"kol_ids": kol_id}).to_list(length=1000)

            if not signals:
                return True

            win_count = 0
            loss_count = 0
            total_return = 0.0
            max_return = -999999.0
            min_return = 999999.0

            for signal in signals:
                price_entry = signal.get("price_entry", 0)
                price_current = signal.get("price_current", 0)

                if price_entry > 0:
                    price_change = (price_current - price_entry) / price_entry * 100
                else:
                    price_change = 0

                total_return += price_change

                if price_change > 0:
                    win_count += 1
                else:
                    loss_count += 1

                if price_change > max_return:
                    max_return = price_change
                if price_change < min_return:
                    min_return = price_change

            total_signals = len(signals)
            success_rate = (win_count / total_signals * 100) if total_signals > 0 else 0
            avg_return = total_return / total_signals if total_signals > 0 else 0

            tags = self._generate_kol_tags(success_rate, avg_return, total_signals, max_return)

            update_data = {
                "success_rate": success_rate,
                "avg_return": avg_return,
                "total_signals": total_signals,
                "win_count": win_count,
                "loss_count": loss_count,
                "tags": tags,
                "update_at": datetime.utcnow()
            }

            await self.db.kols.update_one(
                {"_id": kol["_id"]},
                {"$set": update_data}
            )

            await self._update_kol_performance_vector(kol_id, kol, update_data)

            logger.info(f"Analyzed KOL {kol.get('handle', '')}: success_rate={success_rate:.2f}%, signals={total_signals}")

            return True

        except Exception as e:
            logger.error(f"Error analyzing KOL: {e}")
            return False

    def _generate_kol_tags(self, success_rate: float, avg_return: float, total_signals: int, max_return: float) -> List[str]:
        tags = []

        if success_rate >= 80:
            tags.append("神级预测")
        elif success_rate >= 60:
            tags.append("优质信号源")
        elif success_rate >= 50:
            tags.append("中等信号源")

        if avg_return > 100:
            tags.append("超高收益")
        elif avg_return > 50:
            tags.append("高收益")
        elif avg_return > 20:
            tags.append("稳健收益")

        if max_return > 500:
            tags.append("爆点专家")

        if total_signals > 100:
            tags.append("资深玩家")
        elif total_signals > 50:
            tags.append("活跃信号源")

        if success_rate >= 70 and avg_return > 30:
            tags.append("聪明钱KOL")

        return tags

    async def _update_kol_performance_vector(self, kol_id: str, kol: Dict, stats: Dict):
        try:
            vector_data = {
                "kolId": kol_id,
                "handle": kol.get("handle", ""),
                "period": "all_time",
                "signalCount": stats["total_signals"],
                "winCount": stats["win_count"],
                "totalReturn": stats["avg_return"] * stats["total_signals"],
                "avgReturn": stats["avg_return"],
                "maxReturn": stats.get("max_return", 0),
                "successRate": stats["success_rate"],
                "updateAt": datetime.utcnow().isoformat()
            }

            key = f"kol_performance:{kol_id}:all_time"
            self.redis_client.setex(key, 90 * 24 * 3600, json.dumps(vector_data))

            ranking_key = "kol_performance:ranking:all_time"
            self.redis_client.zadd(ranking_key, {kol_id: stats["success_rate"]})

        except Exception as e:
            logger.error(f"Error updating KOL performance vector: {e}")

    async def update_kol_performance(self):
        try:
            kols = await self.db.kols.find({}).to_list(length=1000)

            for kol in kols:
                await self.analyze_kol(kol)

            logger.info(f"Updated KOL performance for {len(kols)} KOLs")

        except Exception as e:
            logger.error(f"Error in batch updating KOL performance: {e}")

    async def get_kol_ranking(self, sort_by: str = "success_rate", limit: int = 100) -> List[Dict]:
        try:
            kols = await self.db.kols.find({}).sort(sort_by, -1).limit(limit).to_list(length=limit)
            return kols

        except Exception as e:
            logger.error(f"Error getting KOL ranking: {e}")
            return []

    async def get_kol_stats(self, kol_id: str) -> Optional[Dict]:
        try:
            kol = await self.db.kols.find_one({"_id": kol_id})

            if not kol:
                return None

            signals = await self.db.signals.find({"kol_ids": kol_id}).sort("timestamp", -1).to_list(length=1000)

            monthly_signals = {}
            for signal in signals:
                month = datetime.fromtimestamp(signal.get("timestamp", 0)).strftime("%Y-%m")
                if month not in monthly_signals:
                    monthly_signals[month] = {"count": 0, "wins": 0, "returns": []}

                monthly_signals[month]["count"] += 1

                price_entry = signal.get("price_entry", 0)
                price_current = signal.get("price_current", 0)
                if price_entry > 0:
                    price_change = (price_current - price_entry) / price_entry * 100
                    monthly_signals[month]["returns"].append(price_change)
                    if price_change > 0:
                        monthly_signals[month]["wins"] += 1

            token_performance = {}
            for signal in signals:
                token = signal.get("token_symbol", "Unknown")
                if token not in token_performance:
                    token_performance[token] = {"count": 0, "wins": 0}

                token_performance[token]["count"] += 1

                price_entry = signal.get("price_entry", 0)
                price_current = signal.get("price_current", 0)
                if price_entry > 0 and (price_current - price_entry) / price_entry * 100 > 0:
                    token_performance[token]["wins"] += 1

            return {
                "kol": kol,
                "monthly_signals": monthly_signals,
                "token_performance": token_performance,
                "total_signals": len(signals)
            }

        except Exception as e:
            logger.error(f"Error getting KOL stats: {e}")
            return None

    async def process_kol(self, kol_data: Dict) -> bool:
        try:
            handle = kol_data.get("handle", "")

            if not handle:
                return False

            existing = await self.db.kols.find_one({"handle": handle})

            if existing:
                update_fields = {
                    "followers": kol_data.get("followers", existing.get("followers", 0)),
                    "verified": kol_data.get("verified", existing.get("verified", False)),
                    "description": kol_data.get("description", existing.get("description", "")),
                    "update_at": datetime.utcnow()
                }

                await self.db.kols.update_one(
                    {"_id": existing["_id"]},
                    {"$set": update_fields}
                )

                logger.info(f"Updated existing KOL: {handle}")
            else:
                kol_doc = {
                    "handle": handle,
                    "platform": kol_data.get("platform", "twitter"),
                    "followers": kol_data.get("followers", 0),
                    "verified": kol_data.get("verified", False),
                    "description": kol_data.get("description", ""),
                    "success_rate": 0,
                    "avg_return": 0,
                    "total_signals": 0,
                    "win_count": 0,
                    "loss_count": 0,
                    "tags": [],
                    "create_at": datetime.utcnow(),
                    "update_at": datetime.utcnow()
                }

                await self.db.kols.insert_one(kol_doc)
                logger.info(f"Created new KOL: {handle}")

            return True

        except Exception as e:
            logger.error(f"Error processing KOL: {e}")
            return False

    async def get_similar_kols(self, kol_id: str, top_k: int = 10) -> List[Dict]:
        try:
            kol = await self.db.kols.find_one({"_id": kol_id})

            if not kol:
                return []

            similar_kols = await self.db.kols.find({
                "_id": {"$ne": kol_id},
                "success_rate": {"$gte": kol.get("success_rate", 0) - 10, "$lte": kol.get("success_rate", 0) + 10},
                "tags": {"$in": kol.get("tags", [])}
            }).limit(top_k).to_list(length=top_k)

            return similar_kols

        except Exception as e:
            logger.error(f"Error getting similar KOLs: {e}")
            return []

    async def calculate_kol_influence_score(self, kol_id: str) -> float:
        try:
            kol = await self.db.kols.find_one({"_id": kol_id})

            if not kol:
                return 0

            followers = kol.get("followers", 0)
            success_rate = kol.get("success_rate", 0)
            avg_return = kol.get("avg_return", 0)
            total_signals = kol.get("total_signals", 0)
            verified = kol.get("verified", False)

            influence_score = (
                (min(followers / 100000, 10)) * 0.3 +
                (success_rate / 100) * 30 +
                (min(avg_return / 100, 5)) * 10 +
                (min(total_signals / 100, 5)) * 5 +
                (5 if verified else 0)
            )

            return min(influence_score, 100)

        except Exception as e:
            logger.error(f"Error calculating KOL influence score: {e}")
            return 0
