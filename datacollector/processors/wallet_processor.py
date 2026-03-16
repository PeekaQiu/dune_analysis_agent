import json
import logging
import math
from datetime import datetime
from typing import Dict, List, Optional

import redis

logger = logging.getLogger(__name__)


class WalletProcessor:
    def __init__(self, db, redis_addr: str = "localhost:6379"):
        self.db = db
        self.redis_client = redis.Redis.from_url(f"redis://{redis_addr}", decode_responses=True)

    async def analyze_wallet(self, wallet: Dict) -> bool:
        try:
            wallet_id = str(wallet.get("_id", ""))
            if not wallet_id:
                return False

            trades = await self.db.trades.find({"wallet_id": wallet_id}).to_list(length=1000)

            if not trades:
                return True

            total_profit = 0.0
            total_loss = 0.0
            win_count = 0
            loss_count = 0
            total_hold_time = 0.0
            last_active_time = 0

            for trade in trades:
                pnl = trade.get("pnl", 0)

                if pnl > 0:
                    total_profit += pnl
                    win_count += 1
                else:
                    total_loss += abs(pnl)
                    loss_count += 1

                hold_duration = trade.get("hold_duration", 0)
                total_hold_time += hold_duration

                exit_time = trade.get("exit_time", 0)
                if exit_time > last_active_time:
                    last_active_time = exit_time

            total_trades = len(trades)
            win_rate = (win_count / total_trades * 100) if total_trades > 0 else 0
            avg_hold_time = total_hold_time / total_trades if total_trades > 0 else 0

            tags = self._generate_wallet_tags(win_rate, total_profit, total_loss, avg_hold_time, total_trades)

            update_data = {
                "total_profit": total_profit,
                "total_loss": total_loss,
                "win_rate": win_rate,
                "avg_hold_time": avg_hold_time,
                "trades_count": total_trades,
                "success_trades": win_count,
                "failed_trades": loss_count,
                "last_active_time": last_active_time,
                "tags": tags,
                "update_at": datetime.utcnow()
            }

            await self.db.wallets.update_one(
                {"_id": wallet["_id"]},
                {"$set": update_data}
            )

            await self._update_wallet_performance_vector(wallet_id, wallet, update_data)

            logger.info(f"Analyzed wallet {wallet.get('address', '')}: win_rate={win_rate:.2f}%, trades={total_trades}")

            return True

        except Exception as e:
            logger.error(f"Error analyzing wallet: {e}")
            return False

    def _generate_wallet_tags(self, win_rate: float, total_profit: float, total_loss: float, avg_hold_time: float, trades_count: int) -> List[str]:
        tags = []

        if win_rate >= 70:
            tags.append("高频赢家")
        elif win_rate >= 50:
            tags.append("稳健盈利")

        if avg_hold_time < 1:
            tags.append("短线高手")
        elif avg_hold_time > 24:
            tags.append("长期持有者")

        if total_profit > total_loss * 2:
            tags.append("高利润比")

        if trades_count > 50:
            tags.append("活跃交易者")

        if total_profit > 10000:
            tags.append("大户")

        if win_rate >= 60 and total_profit > total_loss:
            tags.append("聪明钱")

        return tags

    async def _update_wallet_performance_vector(self, wallet_id: str, wallet: Dict, stats: Dict):
        try:
            vector_data = {
                "walletId": wallet_id,
                "address": wallet.get("address", ""),
                "winRate": stats["win_rate"],
                "totalProfit": stats["total_profit"],
                "tradesCount": stats["trades_count"],
                "avgHoldTime": stats["avg_hold_time"],
                "tags": stats["tags"],
                "updateAt": datetime.utcnow().isoformat()
            }

            key = f"wallet_performance:{wallet_id}"
            self.redis_client.setex(key, 90 * 24 * 3600, json.dumps(vector_data))

            ranking_key = "wallet_performance:ranking"
            self.redis_client.zadd(ranking_key, {wallet_id: stats["win_rate"]})

            profit_key = "wallet_performance:profit_ranking"
            self.redis_client.zadd(profit_key, {wallet_id: stats["total_profit"]})

        except Exception as e:
            logger.error(f"Error updating wallet performance vector: {e}")

    async def update_wallet_performance(self):
        try:
            wallets = await self.db.wallets.find({}).to_list(length=1000)

            for wallet in wallets:
                await self.analyze_wallet(wallet)

            logger.info(f"Updated wallet performance for {len(wallets)} wallets")

        except Exception as e:
            logger.error(f"Error in batch updating wallet performance: {e}")

    async def get_wallet_ranking(self, sort_by: str = "win_rate", limit: int = 100) -> List[Dict]:
        try:
            wallets = await self.db.wallets.find({}).sort(sort_by, -1).limit(limit).to_list(length=limit)
            return wallets

        except Exception as e:
            logger.error(f"Error getting wallet ranking: {e}")
            return []

    async def get_similar_wallets(self, wallet_id: str, top_k: int = 10) -> List[Dict]:
        try:
            wallet = await self.db.wallets.find_one({"_id": wallet_id})

            if not wallet:
                return []

            similar_wallets = await self.db.wallets.find({
                "_id": {"$ne": wallet_id},
                "win_rate": {"$gte": wallet.get("win_rate", 0) - 10, "$lte": wallet.get("win_rate", 0) + 10},
                "tags": {"$in": wallet.get("tags", [])}
            }).limit(top_k).to_list(length=top_k)

            return similar_wallets

        except Exception as e:
            logger.error(f"Error getting similar wallets: {e}")
            return []

    async def process_trade(self, trade: Dict) -> bool:
        try:
            wallet_address = trade.get("wallet_address", "")

            if not wallet_address:
                return False

            wallet = await self.db.wallets.find_one({"address": wallet_address})

            if not wallet:
                wallet_data = {
                    "address": wallet_address,
                    "chain": trade.get("chain", "unknown"),
                    "type": "unknown",
                    "total_profit": 0,
                    "total_loss": 0,
                    "win_rate": 0,
                    "avg_hold_time": 0,
                    "trades_count": 0,
                    "success_trades": 0,
                    "failed_trades": 0,
                    "tags": [],
                    "create_at": datetime.utcnow(),
                    "update_at": datetime.utcnow()
                }

                result = await self.db.wallets.insert_one(wallet_data)
                wallet_id = str(result.inserted_id)
            else:
                wallet_id = str(wallet["_id"])

            trade["wallet_id"] = wallet_id
            trade["create_at"] = datetime.utcnow()

            await self.db.trades.insert_one(trade)

            return True

        except Exception as e:
            logger.error(f"Error processing trade: {e}")
            return False

    async def get_wallet_stats(self, wallet_id: str) -> Optional[Dict]:
        try:
            wallet = await self.db.wallets.find_one({"_id": wallet_id})

            if not wallet:
                return None

            trades = await self.db.trades.find({"wallet_id": wallet_id}).to_list(length=1000)

            daily_pnl = {}
            for trade in trades:
                date = datetime.fromtimestamp(trade.get("exit_time", 0)).strftime("%Y-%m-%d")
                if date not in daily_pnl:
                    daily_pnl[date] = 0
                daily_pnl[date] += trade.get("pnl", 0)

            monthly_stats = {}
            for trade in trades:
                month = datetime.fromtimestamp(trade.get("exit_time", 0)).strftime("%Y-%m")
                if month not in monthly_stats:
                    monthly_stats[month] = {"profit": 0, "loss": 0, "trades": 0}

                pnl = trade.get("pnl", 0)
                if pnl > 0:
                    monthly_stats[month]["profit"] += pnl
                else:
                    monthly_stats[month]["loss"] += abs(pnl)
                monthly_stats[month]["trades"] += 1

            return {
                "wallet": wallet,
                "daily_pnl": daily_pnl,
                "monthly_stats": monthly_stats,
                "total_trades": len(trades)
            }

        except Exception as e:
            logger.error(f"Error getting wallet stats: {e}")
            return None
