#!/usr/bin/env python3
"""
Unified Username OSINT Lookup
Checks if a username exists on multiple platforms on github (GitHub, Facebook, Twitter, LinkedIn, Instagram).
Outputs JSON only for Go integration.
"""

import json
import sys
import requests
from typing import Dict


def lookup_github_user(username: str) -> Dict:
    try:
        url = f"https://api.github.com/users/{username}"
        response = requests.get(url, timeout=10)
        
        if response.status_code == 200:
            github_data = response.json()
            return {
                "login": github_data.get("login"),
                "name": github_data.get("name"),
                "bio": github_data.get("bio"),
                "company": github_data.get("company"),
                "blog": github_data.get("blog"),
                "location": github_data.get("location"),
                "email": github_data.get("email"),
                "twitter_username": github_data.get("twitter_username"),
                "public_repos": github_data.get("public_repos"),
                "public_gists": github_data.get("public_gists"),
                "followers": github_data.get("followers"),
                "following": github_data.get("following"),
                "created_at": github_data.get("created_at"),
                "updated_at": github_data.get("updated_at"),
                "avatar_url": github_data.get("avatar_url"),
                "html_url": github_data.get("html_url"),
                "type": github_data.get("type"),
                "hireable": github_data.get("hireable")
            }
        return {}
    except:
        return {}


def get_github_social_accounts(username: str) -> Dict[str, bool]:
    try:
        url = f"https://api.github.com/users/{username}/social_accounts"
        response = requests.get(url, timeout=10)
        
        if response.status_code == 200:
            social_accounts = response.json()
            results = {
                "facebook_found": False,
                "twitter_found": False,
                "linkedin_found": False,
                "instagram_found": False
            }
            
            for account in social_accounts:
                url_lower = account.get("url", "").lower()
                
                if "facebook.com" in url_lower:
                    results["facebook_found"] = True
                elif "twitter.com" in url_lower or "x.com" in url_lower:
                    results["twitter_found"] = True
                elif "linkedin.com" in url_lower:
                    results["linkedin_found"] = True
                elif "instagram.com" in url_lower:
                    results["instagram_found"] = True
            
            return results
        return {
            "facebook_found": False,
            "twitter_found": False,
            "linkedin_found": False,
            "instagram_found": False
        }
    except:
        return {
            "facebook_found": False,
            "twitter_found": False,
            "linkedin_found": False,
            "instagram_found": False
        }


def lookup_all_platforms(username: str) -> Dict:
    results = {
        "username": username,
        "github_info": {},
        "facebook_found": False,
        "twitter_found": False,
        "linkedin_found": False,
        "instagram_found": False,
        "errors": []
    }
    
    try:
        results["github_info"] = lookup_github_user(username)
    except Exception as e:
        results["errors"].append(f"GitHub lookup error: {str(e)}")
    
    try:
        social_accounts = get_github_social_accounts(username)
        results["facebook_found"] = social_accounts["facebook_found"]
        results["twitter_found"] = social_accounts["twitter_found"]
        results["linkedin_found"] = social_accounts["linkedin_found"]
        results["instagram_found"] = social_accounts["instagram_found"]
    except Exception as e:
        results["errors"].append(f"Social accounts lookup error: {str(e)}")
    
    return results


def main():
    if len(sys.argv) < 2:
        error_result = {
            "error": "Usage: python username_lookup.py <username>"
        }
        print(json.dumps(error_result, indent=2))
        sys.exit(1)
    
    username = sys.argv[1]
    if username.startswith('@'):
        username = username[1:]
    
    results = lookup_all_platforms(username)
    print(json.dumps(results, indent=2))


if __name__ == "__main__":
    main()
