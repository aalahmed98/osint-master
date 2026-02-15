#!/usr/bin/env python3
"""
Full Name OSINT Lookup
Performs directory lookups and discovers public social profiles based on full name.
Finds multiple people with the same name (up to 10) and groups their data by person.
Outputs JSON only for Go integration.
"""

import json
import sys
import requests
import re
import time
from typing import Dict, List, Optional
from dataclasses import dataclass, field, asdict
from bs4 import BeautifulSoup


@dataclass
class PersonProfile:
    """Represents a single person's grouped information."""
    person_id: int
    full_name: str
    age: Optional[int] = None
    location: Optional[str] = None  # "City, State" format
    phone_numbers: List[str] = field(default_factory=list)
    emails: List[str] = field(default_factory=list)
    addresses: List[str] = field(default_factory=list)
    social_profiles: List[str] = field(default_factory=list)
    relatives: List[str] = field(default_factory=list)
    confidence_score: float = 0.0  # How confident we are this is one person


def extract_phone_area_code(phone: str) -> Optional[str]:
    """Extract area code from phone number."""
    if not phone:
        return None
    # Remove all non-digits
    digits = re.sub(r'\D', '', phone)
    if len(digits) >= 10:
        return digits[:3]
    return None


def normalize_location(city: Optional[str], state: Optional[str]) -> Optional[str]:
    """Normalize location to 'City, State' format."""
    if not city and not state:
        return None
    city = city.strip() if city else ""
    state = state.strip() if state else ""
    if city and state:
        return f"{city}, {state}"
    elif state:
        return state
    elif city:
        return city
    return None


def calculate_location_match(loc1: Optional[str], loc2: Optional[str]) -> float:
    """Calculate similarity score between two locations (0.0 to 1.0)."""
    if not loc1 or not loc2:
        return 0.0
    loc1_lower = loc1.lower().strip()
    loc2_lower = loc2.lower().strip()
    
    if loc1_lower == loc2_lower:
        return 1.0
    
    # Check if one contains the other
    if loc1_lower in loc2_lower or loc2_lower in loc1_lower:
        return 0.7
    
    # Check if they share city or state
    parts1 = set(loc1_lower.split(','))
    parts2 = set(loc2_lower.split(','))
    common = parts1.intersection(parts2)
    if common:
        return 0.5
    
    return 0.0


def calculate_age_match(age1: Optional[int], age2: Optional[int]) -> float:
    """Calculate similarity score between two ages."""
    if age1 is None or age2 is None:
        return 0.0
    diff = abs(age1 - age2)
    if diff == 0:
        return 1.0
    elif diff <= 2:
        return 0.8
    elif diff <= 5:
        return 0.5
    else:
        return 0.0


def calculate_phone_match(phone1: Optional[str], phone2: Optional[str]) -> float:
    """Calculate similarity score between two phone numbers."""
    if not phone1 or not phone2:
        return 0.0
    
    area1 = extract_phone_area_code(phone1)
    area2 = extract_phone_area_code(phone2)
    
    if area1 and area2:
        if area1 == area2:
            return 0.6
    return 0.0


def should_group_profiles(profile1: PersonProfile, profile2: PersonProfile) -> bool:
    """
    Determine if two profiles should be grouped together as the same person.
    Uses location, age, and phone area code matching.
    """
    score = 0.0
    
    # Location matching (weight: 0.4)
    loc_match = calculate_location_match(profile1.location, profile2.location)
    score += loc_match * 0.4
    
    # Age matching (weight: 0.3)
    age_match = calculate_age_match(profile1.age, profile2.age)
    score += age_match * 0.3
    
    # Phone area code matching (weight: 0.2)
    phone_match = 0.0
    for p1 in profile1.phone_numbers:
        for p2 in profile2.phone_numbers:
            phone_match = max(phone_match, calculate_phone_match(p1, p2))
    score += phone_match * 0.2
    
    # If they share an email or exact phone, definitely same person
    if profile1.emails and profile2.emails:
        if set(profile1.emails).intersection(set(profile2.emails)):
            return True
    
    if profile1.phone_numbers and profile2.phone_numbers:
        # Normalize and compare
        p1_norm = [re.sub(r'\D', '', p) for p in profile1.phone_numbers]
        p2_norm = [re.sub(r'\D', '', p) for p in profile2.phone_numbers]
        if set(p1_norm).intersection(set(p2_norm)):
            return True
    
    # Threshold for grouping
    return score >= 0.5


def merge_profiles(profile1: PersonProfile, profile2: PersonProfile) -> PersonProfile:
    """Merge two profiles into one, combining all unique data."""
    merged = PersonProfile(
        person_id=profile1.person_id,
        full_name=profile1.full_name,
        age=profile1.age or profile2.age,
        location=profile1.location or profile2.location
    )
    
    # Merge phone numbers (unique)
    merged.phone_numbers = list(set(profile1.phone_numbers + profile2.phone_numbers))
    
    # Merge emails (unique)
    merged.emails = list(set(profile1.emails + profile2.emails))
    
    # Merge addresses (unique)
    merged.addresses = list(set(profile1.addresses + profile2.addresses))
    
    # Merge social profiles (unique)
    merged.social_profiles = list(set(profile1.social_profiles + profile2.social_profiles))
    
    # Merge relatives (unique)
    merged.relatives = list(set(profile1.relatives + profile2.relatives))
    
    # Update confidence score
    merged.confidence_score = max(profile1.confidence_score, profile2.confidence_score) + 0.1
    
    return merged


def check_robots_txt(base_url: str) -> bool:
    """
    Check if scraping is allowed according to robots.txt.
    
    Args:
        base_url: Base URL of the website (e.g., "https://example.com")
    
    Returns:
        True if scraping appears allowed, False if disallowed
    """
    try:
        robots_url = f"{base_url.rstrip('/')}/robots.txt"
        response = requests.get(robots_url, timeout=5)
        
        if response.status_code == 200:
            robots_content = response.text.lower()
            # Simple check - look for "User-agent: *" and "Disallow: /"
            if 'user-agent: *' in robots_content:
                if 'disallow: /' in robots_content:
                    return False
        return True  # If robots.txt doesn't exist or allows scraping
    except:
        return True  # Assume allowed if we can't check


def get_browser_headers() -> Dict[str, str]:
    """Return headers that mimic a real browser to avoid blocking."""
    return {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
        'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8',
        'Accept-Language': 'en-US,en;q=0.5',
        'Accept-Encoding': 'gzip, deflate',
        'Connection': 'keep-alive',
        'Upgrade-Insecure-Requests': '1',
    }


def scrape_with_rate_limit(url: str, delay: float = 2.0, max_retries: int = 3) -> Optional[BeautifulSoup]:
    """
    Scrape a URL with rate limiting and error handling.
    
    Args:
        url: URL to scrape
        delay: Delay between requests in seconds (default: 2.0)
        max_retries: Maximum number of retry attempts
    
    Returns:
        BeautifulSoup object or None if failed
    """
    headers = get_browser_headers()
    
    for attempt in range(max_retries):
        try:
            # Rate limiting: wait before request
            if attempt > 0:
                time.sleep(delay * (attempt + 1))  # Exponential backoff
            else:
                time.sleep(delay)
            
            response = requests.get(url, headers=headers, timeout=10)
            response.raise_for_status()
            
            # Parse HTML
            soup = BeautifulSoup(response.content, 'lxml')
            return soup
            
        except requests.exceptions.RequestException as e:
            if attempt == max_retries - 1:
                print(f"Failed to scrape {url} after {max_retries} attempts: {e}", file=sys.stderr)
            continue
        except Exception as e:
            if attempt == max_retries - 1:
                print(f"Unexpected error scraping {url}: {e}", file=sys.stderr)
            continue
    
    return None


def extract_person_data_from_html(soup: BeautifulSoup) -> List[Dict]:
    """
    Extract person data from HTML soup.
    This is a generic parser - you'll need to customize it for specific sites.
    
    Args:
        soup: BeautifulSoup object containing HTML
    
    Returns:
        List of person data dictionaries
    """
    results = []
    
    # Generic extraction patterns - customize based on target site structure
    # This is a template that you'll need to adapt to specific websites
    
    # Example: Look for common patterns in people search sites
    # You'll need to inspect the HTML structure of your target site
    
    # Pattern 1: Look for divs/containers with person info
    person_containers = soup.find_all(['div', 'article', 'section'], 
                                      class_=re.compile(r'person|result|profile|listing', re.I))
    
    for container in person_containers[:20]:  # Limit to first 20 results
        person_data = {}
        
        # Extract name (usually in h2, h3, or strong tags)
        name_elem = container.find(['h2', 'h3', 'h4', 'strong', 'span'], 
                                   class_=re.compile(r'name|person-name', re.I))
        if name_elem:
            # Skip if name doesn't match our search
            pass
        
        # Extract age
        age_elem = container.find(text=re.compile(r'\b\d{1,3}\s*(?:years?\s*old|yrs?\.?|age)', re.I))
        if age_elem:
            age_match = re.search(r'(\d{1,3})', age_elem)
            if age_match:
                person_data['age'] = int(age_match.group(1))
        
        # Extract location (city, state)
        location_elem = container.find(['span', 'div', 'p'], 
                                       class_=re.compile(r'location|city|address', re.I))
        if location_elem:
            location_text = location_elem.get_text(strip=True)
            # Try to parse "City, State" format
            location_match = re.search(r'([^,]+),\s*([A-Z]{2})', location_text)
            if location_match:
                person_data['city'] = location_match.group(1).strip()
                person_data['state'] = location_match.group(2).strip()
        
        # Extract phone number
        phone_elem = container.find(text=re.compile(r'\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}'))
        if phone_elem:
            phone_match = re.search(r'\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}', phone_elem)
            if phone_match:
                person_data['phone'] = phone_match.group(0)
        
        # Extract email
        email_elem = container.find(text=re.compile(r'[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}'))
        if email_elem:
            email_match = re.search(r'[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}', email_elem)
            if email_match:
                person_data['email'] = email_match.group(0)
        
        # Extract address
        address_elem = container.find(['span', 'div', 'p'], 
                                      class_=re.compile(r'address|street', re.I))
        if address_elem:
            person_data['address'] = address_elem.get_text(strip=True)
        
        # Extract social profiles
        social_links = container.find_all('a', href=re.compile(r'(linkedin|facebook|twitter|instagram)\.com'))
        if social_links:
            person_data['social_profile'] = social_links[0].get('href', '')
        
        # Only add if we found at least some data
        if person_data:
            results.append(person_data)
    
    return results


def search_people_free_api(first_name: str, last_name: str) -> List[Dict]:
    """
    Search for people using web scraping (free, but check legal/ethical guidelines).
    Returns a list of raw person data dictionaries.
    
    IMPORTANT LEGAL/ETHICAL NOTES:
    - Web scraping is FREE (no API costs)
    - Always check robots.txt: https://example.com/robots.txt
    - Respect rate limits (we use 2+ second delays)
    - Check Terms of Service - some sites prohibit scraping
    - Only scrape publicly available data (no login required)
    - Be respectful of server resources
    - Consider privacy laws (GDPR, CCPA) when handling personal data
    
    Args:
        first_name: First name to search
        last_name: Last name to search
    
    Returns:
        List of person data dictionaries
    """
    results = []
    full_name = f"{first_name} {last_name}"
    
    # NOTE: This is a template implementation
    # You need to customize URLs and parsing logic for specific sites
    # Many people search sites have anti-scraping measures, so this may not work on all sites
    
    # Example search URLs (you'll need to find actual free people search sites)
    # These are examples - you'll need to find sites that allow scraping or have public APIs
    
    search_urls = [
        # Example: You would add actual search URLs here
        # "https://example-people-search.com/search?q={first_name}+{last_name}",
    ]
    
    # If no URLs configured, return empty (user needs to add their own)
    if not search_urls:
        # For demonstration, we'll show the structure but return empty
        # In production, you'd add actual search URLs here
        return results
    
    for url_template in search_urls:
        try:
            # Format URL with search terms
            search_url = url_template.format(
                first_name=first_name.replace(' ', '+'),
                last_name=last_name.replace(' ', '+')
            )
            
            # Scrape with rate limiting
            soup = scrape_with_rate_limit(search_url, delay=2.0)
            
            if soup:
                # Extract person data from HTML
                person_data = extract_person_data_from_html(soup)
                results.extend(person_data)
                
                # Limit total results to avoid too much data
                if len(results) >= 50:
                    break
            
            # Be respectful - wait between different sites
            time.sleep(3)
            
        except Exception as e:
            # Continue to next URL if one fails
            print(f"Error searching {url_template}: {e}", file=sys.stderr)
            continue
    
    return results


def create_profile_from_data(data: Dict, person_id: int, full_name: str) -> PersonProfile:
    """Create a PersonProfile from raw data dictionary."""
    profile = PersonProfile(
        person_id=person_id,
        full_name=full_name,
        age=data.get("age"),
        location=normalize_location(data.get("city"), data.get("state"))
    )
    
    if data.get("phone"):
        profile.phone_numbers.append(data["phone"])
    if data.get("email"):
        profile.emails.append(data["email"])
    if data.get("address"):
        profile.addresses.append(data["address"])
    if data.get("social_profile"):
        profile.social_profiles.append(data["social_profile"])
    if data.get("relatives"):
        if isinstance(data["relatives"], list):
            profile.relatives.extend(data["relatives"])
        else:
            profile.relatives.append(data["relatives"])
    
    profile.confidence_score = 0.5  # Base confidence
    
    return profile


def group_people_profiles(raw_data: List[Dict], first_name: str, last_name: str) -> List[PersonProfile]:
    """
    Group raw person data into distinct PersonProfile objects.
    Uses location, age, and phone matching to ensure data belongs to the same person.
    """
    if not raw_data:
        return []
    
    full_name = f"{first_name} {last_name}"
    profiles = []
    
    # Create initial profiles from raw data
    for idx, data in enumerate(raw_data):
        profile = create_profile_from_data(data, idx, full_name)
        profiles.append(profile)
    
    # Group profiles that likely belong to the same person
    grouped = []
    used_indices = set()
    
    for i, profile1 in enumerate(profiles):
        if i in used_indices:
            continue
        
        current_group = profile1
        used_indices.add(i)
        
        # Try to merge with other profiles
        for j, profile2 in enumerate(profiles[i+1:], start=i+1):
            if j in used_indices:
                continue
            
            if should_group_profiles(current_group, profile2):
                current_group = merge_profiles(current_group, profile2)
                used_indices.add(j)
        
        grouped.append(current_group)
    
    return grouped


def lookup_fullname(first_name: str, last_name: str, max_results: int = 10) -> Dict:
    """
    Perform OSINT lookup on a full name.
    Finds multiple people with the same name and groups their data.
    
    Args:
        first_name: First name
        last_name: Last name
        max_results: Maximum number of distinct people to return (default: 10)
    
    Returns:
        Dictionary with lookup results in JSON format
    """
    results = {
        "search_name": {
            "first_name": first_name,
            "last_name": last_name,
            "formatted": f"{first_name} {last_name}"
        },
        "people_found": [],
        "total_count": 0,
        "errors": []
    }
    
    try:
        # Step 1: Search for people using free APIs/services
        raw_data = search_people_free_api(first_name, last_name)
        
        if not raw_data:
            # If no API data, return empty results
            # In a real implementation, you'd have actual API calls here
            results["errors"].append("No data sources available. API integration needed.")
            return results
        
        # Step 2: Group raw data into distinct people
        grouped_profiles = group_people_profiles(raw_data, first_name, last_name)
        
        # Step 3: Limit to max_results and convert to dict
        limited_profiles = grouped_profiles[:max_results]
        
        results["people_found"] = [asdict(profile) for profile in limited_profiles]
        results["total_count"] = len(limited_profiles)
        
    except Exception as e:
        results["errors"].append(f"Error during lookup: {str(e)}")
    
    return results


def main():
    """Main entry point - accepts command line arguments and outputs JSON."""
    if len(sys.argv) < 3:
        error_result = {
            "error": "Usage: python name_lookup.py <first_name> <last_name> [max_results]"
        }
        print(json.dumps(error_result, indent=2))
        sys.exit(1)
    
    first_name = sys.argv[1]
    last_name = sys.argv[2]
    max_results = int(sys.argv[3]) if len(sys.argv) > 3 else 10
    
    # Perform lookup
    results = lookup_fullname(first_name, last_name, max_results)
    
    # Output JSON only (required for Go integration)
    print(json.dumps(results, indent=2))


if __name__ == "__main__":
    main()
