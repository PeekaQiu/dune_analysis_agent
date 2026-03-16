import asyncio
import logging
import re
from datetime import datetime, timedelta
from typing import Dict, List, Optional

import aiohttp

logger = logging.getLogger(__name__)


class XCollector:
    def __init__(self, api_key: str, api_secret: str, db):
        self.api_key = api_key
        self.api_secret = api_secret
        self.db = db
        self.base_url = "https://api.twitter.com/2"
        self.bearer_token = api_key

        self.token_pattern = re.compile(r'\$([A-Za-z0-9]+)', re.IGNORECASE)
        self.address_pattern = re.compile(r'0x[a-fA-F0-9]{40}')
        self.ca_pattern = re.compile(r'CA[:\s]*([A-Za-z0-9]+)', re.IGNORECASE)

        self.kol_accounts = [
            "lookonchain",
            "spotonchain",
            "defi_mochi",
            "defiultrasound",
            "elonmusk",
        ]

    async def collect_kol_signals(self) -> List[Dict]:
        signals = []

        try:
            for handle in self.kol_accounts:
                tweets = await self._get_user_tweets(handle, max_results=10)

                for tweet in tweets:
                    signal = self._parse_tweet(tweet, handle)
                    if signal:
                        signals.append(signal)

                await asyncio.sleep(1)

            search_terms = ["$SOL", "$ETH", "$BTC", "new token", "gem"]
            for term in search_terms:
                tweets = await self._search_tweets(term, max_results=20)

                for tweet in tweets:
                    signal = self._parse_tweet(tweet, tweet.get('author_id', ''))
                    if signal:
                        signals.append(signal)

                await asyncio.sleep(1)

        except Exception as e:
            logger.error(f"Error collecting from X: {e}")

        return signals

    async def _get_user_tweets(self, username: str, max_results: int = 10) -> List[Dict]:
        try:
            user_id = await self._get_user_id(username)
            if not user_id:
                return []

            url = f"{self.base_url}/users/{user_id}/tweets"
            params = {
                "max_results": max_results,
                "tweet.fields": "created_at,public_metrics,entities,context_annotations",
                "exclude": "retweets,replies"
            }

            headers = {
                "Authorization": f"Bearer {self.bearer_token}"
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, headers=headers, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', [])
                    else:
                        logger.warning(f"Failed to get tweets for {username}: {resp.status}")

        except Exception as e:
            logger.error(f"Error getting user tweets: {e}")

        return []

    async def _search_tweets(self, query: str, max_results: int = 20) -> List[Dict]:
        try:
            url = f"{self.base_url}/tweets/search/recent"
            params = {
                "query": f"{query} -is:retweet -is:reply has:mentions",
                "max_results": max_results,
                "tweet.fields": "created_at,public_metrics,author_id",
                "sort_order": "relevancy"
            }

            headers = {
                "Authorization": f"Bearer {self.bearer_token}"
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, headers=headers, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', [])
                    else:
                        logger.warning(f"Search failed: {resp.status}")

        except Exception as e:
            logger.error(f"Error searching tweets: {e}")

        return []

    async def _get_user_id(self, username: str) -> Optional[str]:
        try:
            url = f"{self.base_url}/users/by/username/{username}"
            headers = {
                "Authorization": f"Bearer {self.bearer_token}"
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, headers=headers) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        return data.get('data', {}).get('id')

        except Exception as e:
            logger.error(f"Error getting user ID: {e}")

        return None

    def _parse_tweet(self, tweet: Dict, author: str) -> Optional[Dict]:
        try:
            text = tweet.get('text', '')

            token_symbols = self.token_pattern.findall(text)
            addresses = self.address_pattern.findall(text)
            ca_matches = self.ca_pattern.findall(text)

            if not token_symbols and not addresses:
                return None

            created_at = tweet.get('created_at', datetime.utcnow().isoformat())
            if isinstance(created_at, str):
                created_at = datetime.fromisoformat(created_at.replace('Z', '+00:00'))
                timestamp = int(created_at.timestamp())
            else:
                timestamp = int(datetime.utcnow().timestamp())

            public_metrics = tweet.get('public_metrics', {})
            engagement_score = (
                public_metrics.get('like_count', 0) * 1 +
                public_metrics.get('retweet_count', 0) * 2 +
                public_metrics.get('reply_count', 0) * 0.5
            )

            signal = {
                "token_address": addresses[0] if addresses else "",
                "token_symbol": token_symbols[0] if token_symbols else (ca_matches[0] if ca_matches else "UNKNOWN"),
                "chain": "solana" if "$SOL" in text.upper() else ("ethereum" if "$ETH" in text.upper() else "bsc"),
                "source": f"twitter_{author}",
                "signal_type": 2,
                "price_entry": 0,
                "price_current": 0,
                "timestamp": timestamp,
                "status": 0,
                "kol_ids": [author],
                "metadata": {
                    "tweet_id": tweet.get('id', ''),
                    "author": author,
                    "text": text[:500],
                    "engagement_score": engagement_score,
                    "likes": public_metrics.get('like_count', 0),
                    "retweets": public_metrics.get('retweet_count', 0),
                    "replies": public_metrics.get('reply_count', 0),
                }
            }

            return signal

        except Exception as e:
            logger.error(f"Error parsing tweet: {e}")
            return None

    async def get_kol_profile(self, handle: str) -> Optional[Dict]:
        try:
            url = f"{self.base_url}/users/by/username/{handle}"
            params = {
                "user.fields": "public_metrics,description,verified"
            }
            headers = {
                "Authorization": f"Bearer {self.bearer_token}"
            }

            async with aiohttp.ClientSession() as session:
                async with session.get(url, headers=headers, params=params) as resp:
                    if resp.status == 200:
                        data = await resp.json()
                        user = data.get('data', {})
                        public_metrics = user.get('public_metrics', {})

                        return {
                            "handle": handle,
                            "platform": "twitter",
                            "followers": public_metrics.get('followers_count', 0),
                            "following": public_metrics.get('following_count', 0),
                            "tweet_count": public_metrics.get('tweet_count', 0),
                            "verified": user.get('verified', False),
                            "description": user.get('description', ''),
                        }

        except Exception as e:
            logger.error(f"Error getting KOL profile: {e}")

        return None

    async def monitor_mentions(self, keywords: List[str], callback):
        logger.info(f"Starting mention monitoring for keywords: {keywords}")

        while True:
            try:
                for keyword in keywords:
                    tweets = await self._search_tweets(keyword, max_results=10)

                    for tweet in tweets:
                        signal = self._parse_tweet(tweet, tweet.get('author_id', ''))
                        if signal:
                            await callback(signal)

                    await asyncio.sleep(10)

                await asyncio.sleep(60)

            except Exception as e:
                logger.error(f"Error in mention monitoring: {e}")
                await asyncio.sleep(300)
