import asyncio
import json
import logging
import os
import signal
import sys
from datetime import datetime, timedelta
from typing import Dict, List, Optional

import aiohttp
import motor.motor_asyncio
import pymongo
from dotenv import load_dotenv

from collectors.dune_collector import DuneCollector
from collectors.x_collector import XCollector
from collectors.fourmeme_collector import FourMemeCollector
from collectors.price_collector import PriceCollector
from processors.signal_processor import SignalProcessor
from processors.wallet_processor import WalletProcessor
from processors.kol_processor import KOLProcessor

load_dotenv()

logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
    handlers=[
        logging.StreamHandler(sys.stdout),
        logging.FileHandler('datacollector.log')
    ]
)
logger = logging.getLogger(__name__)


class DataCollector:
    def __init__(self):
        self.mongo_uri = os.getenv('MONGO_URI', 'mongodb://localhost:27017')
        self.db_name = os.getenv('DB_NAME', 'signal_backtest')
        self.redis_addr = os.getenv('REDIS_ADDR', 'localhost:6379')

        self.mongo_client = None
        self.db = None

        self.dune_collector = None
        self.x_collector = None
        self.fourmeme_collector = None
        self.price_collector = None

        self.signal_processor = None
        self.wallet_processor = None
        self.kol_processor = None

        self.running = False
        self.tasks = []

    async def initialize(self):
        logger.info("Initializing data collector...")

        self.mongo_client = motor.motor_asyncio.AsyncIOMotorClient(self.mongo_uri)
        self.db = self.mongo_client[self.db_name]

        await self._ensure_indexes()

        self.dune_collector = DuneCollector(
            api_key=os.getenv('DUNE_API_KEY'),
            db=self.db
        )
        self.x_collector = XCollector(
            api_key=os.getenv('X_API_KEY'),
            api_secret=os.getenv('X_API_SECRET'),
            db=self.db
        )
        self.fourmeme_collector = FourMemeCollector(db=self.db)
        self.price_collector = PriceCollector(db=self.db)

        self.signal_processor = SignalProcessor(db=self.db, redis_addr=self.redis_addr)
        self.wallet_processor = WalletProcessor(db=self.db, redis_addr=self.redis_addr)
        self.kol_processor = KOLProcessor(db=self.db, redis_addr=self.redis_addr)

        logger.info("Data collector initialized successfully")

    async def _ensure_indexes(self):
        await self.db.signals.create_index([("token_address", pymongo.ASCENDING)])
        await self.db.signals.create_index([("timestamp", pymongo.DESCENDING)])
        await self.db.signals.create_index([("kol_ids", pymongo.ASCENDING)])
        await self.db.signals.create_index([("wallet_ids", pymongo.ASCENDING)])

        await self.db.wallets.create_index([("address", pymongo.ASCENDING)], unique=True)
        await self.db.wallets.create_index([("win_rate", pymongo.DESCENDING)])

        await self.db.kols.create_index([("handle", pymongo.ASCENDING)], unique=True)
        await self.db.kols.create_index([("success_rate", pymongo.DESCENDING)])

        await self.db.price_data.create_index([("token_address", pymongo.ASCENDING), ("timestamp", pymongo.DESCENDING)])

        await self.db.trades.create_index([("wallet_id", pymongo.ASCENDING)])
        await self.db.trades.create_index([("signal_id", pymongo.ASCENDING)])

        logger.info("Database indexes created")

    async def collect_signals(self):
        while self.running:
            try:
                logger.info("Collecting signals from all sources...")

                fourmeme_signals = await self.fourmeme_collector.collect()
                logger.info(f"Collected {len(fourmeme_signals)} signals from Four Meme")

                for signal in fourmeme_signals:
                    await self.signal_processor.process_signal(signal)

                dune_signals = await self.dune_collector.collect_smart_money_signals()
                logger.info(f"Collected {len(dune_signals)} signals from Dune")

                for signal in dune_signals:
                    await self.signal_processor.process_signal(signal)

                x_signals = await self.x_collector.collect_kol_signals()
                logger.info(f"Collected {len(x_signals)} signals from X")

                for signal in x_signals:
                    await self.signal_processor.process_signal(signal)

            except Exception as e:
                logger.error(f"Error collecting signals: {e}")

            await asyncio.sleep(300)

    async def collect_prices(self):
        while self.running:
            try:
                logger.info("Collecting price data...")

                signals = await self.db.signals.find({"status": {"$in": [0, 1]}}).to_list(length=1000)

                for signal in signals:
                    price_data = await self.price_collector.collect_price(
                        signal['token_address'],
                        signal.get('chain', 'bsc')
                    )

                    if price_data:
                        await self.db.price_data.insert_one(price_data)

                        await self.db.signals.update_one(
                            {"_id": signal['_id']},
                            {
                                "$set": {
                                    "price_current": price_data['price'],
                                    "update_at": datetime.utcnow()
                                }
                            }
                        )

                        if price_data['price'] > signal.get('price_peak', 0):
                            await self.db.signals.update_one(
                                {"_id": signal['_id']},
                                {"$set": {"price_peak": price_data['price']}}
                            )

                        if price_data['price'] < signal.get('price_low', float('inf')):
                            await self.db.signals.update_one(
                                {"_id": signal['_id']},
                                {"$set": {"price_low": price_data['price']}}
                            )

                logger.info(f"Updated prices for {len(signals)} signals")

            except Exception as e:
                logger.error(f"Error collecting prices: {e}")

            await asyncio.sleep(60)

    async def analyze_wallets(self):
        while self.running:
            try:
                logger.info("Analyzing wallets...")

                wallets = await self.db.wallets.find().to_list(length=100)

                for wallet in wallets:
                    await self.wallet_processor.analyze_wallet(wallet)

                logger.info(f"Analyzed {len(wallets)} wallets")

            except Exception as e:
                logger.error(f"Error analyzing wallets: {e}")

            await asyncio.sleep(600)

    async def analyze_kols(self):
        while self.running:
            try:
                logger.info("Analyzing KOLs...")

                kols = await self.db.kols.find().to_list(length=100)

                for kol in kols:
                    await self.kol_processor.analyze_kol(kol)

                logger.info(f"Analyzed {len(kols)} KOLs")

            except Exception as e:
                logger.error(f"Error analyzing KOLs: {e}")

            await asyncio.sleep(600)

    async def update_vector_store(self):
        while self.running:
            try:
                logger.info("Updating vector store...")

                await self.signal_processor.update_signal_kol_relations()
                await self.wallet_processor.update_wallet_performance()
                await self.kol_processor.update_kol_performance()

                logger.info("Vector store updated")

            except Exception as e:
                logger.error(f"Error updating vector store: {e}")

            await asyncio.sleep(1800)

    async def run(self):
        await self.initialize()
        self.running = True

        self.tasks = [
            asyncio.create_task(self.collect_signals()),
            asyncio.create_task(self.collect_prices()),
            asyncio.create_task(self.analyze_wallets()),
            asyncio.create_task(self.analyze_kols()),
            asyncio.create_task(self.update_vector_store()),
        ]

        logger.info("All collection tasks started")

        try:
            await asyncio.gather(*self.tasks)
        except asyncio.CancelledError:
            logger.info("Tasks cancelled")
        except Exception as e:
            logger.error(f"Error in main loop: {e}")

    async def stop(self):
        logger.info("Stopping data collector...")
        self.running = False

        for task in self.tasks:
            task.cancel()

        await asyncio.gather(*self.tasks, return_exceptions=True)

        if self.mongo_client:
            self.mongo_client.close()

        logger.info("Data collector stopped")


def handle_signals(collector: DataCollector):
    def signal_handler(signum, frame):
        logger.info(f"Received signal {signum}")
        asyncio.create_task(collector.stop())

    signal.signal(signal.SIGINT, signal_handler)
    signal.signal(signal.SIGTERM, signal_handler)


async def main():
    collector = DataCollector()
    handle_signals(collector)

    try:
        await collector.run()
    except Exception as e:
        logger.error(f"Fatal error: {e}")
        sys.exit(1)


if __name__ == "__main__":
    asyncio.run(main())
