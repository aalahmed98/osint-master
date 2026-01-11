"""
Unified IP OSINT Lookup
Checks if a IP exists and retreive the info related to it
Outputs JSON only for Go integration.
"""

import json
import sys
import requests
from typing import Dict

def lookup_ip(ip: str, show_all: bool = False) -> Dict:
    if show_all:
        # Return all fields from API
        results = {
            "query": "",
            "status": "",
            "continent": "",
            "continentCode": "",
            "country": "",
            "countryCode": "",
            "region": "",
            "regionName": "",
            "city": "",
            "district": "",
            "zip": "",
            "lat": 0.0,
            "lon": 0.0,
            "timezone": "",
            "offset": 0,
            "currency": "",
            "isp": "",
            "org": "",
            "as": "",
            "asname": "",
            "mobile": False,
            "proxy": False,
            "hosting": False,
            "errors": []
        }
    else:
        # Return filtered fields
        results = {
            "IP": "",
            "ISP_found": "",
            "City_found": "",
            "Country_found": "",
            "ASN_found": "",
            "Known_Issues_found": "",
            "errors": []
        }

    try:
        # Query ip-api.com for IP information
        url = f"http://ip-api.com/json/{ip}"
        response = requests.get(url, timeout=10)

        if response.status_code == 200:
            try:
                ip_data = response.json()
            except json.JSONDecodeError as e:
                results["errors"].append(f"JSON decode error: {str(e)}")
                return results
            
            # Check if the query was successful
            if ip_data.get("status") == "success":
                if show_all:
                    # Return all fields
                    results["query"] = ip_data.get("query", "")
                    results["status"] = ip_data.get("status", "")
                    results["continent"] = ip_data.get("continent", "")
                    results["continentCode"] = ip_data.get("continentCode", "")
                    results["country"] = ip_data.get("country", "")
                    results["countryCode"] = ip_data.get("countryCode", "")
                    results["region"] = ip_data.get("region", "")
                    results["regionName"] = ip_data.get("regionName", "")
                    results["city"] = ip_data.get("city", "")
                    results["district"] = ip_data.get("district", "")
                    results["zip"] = ip_data.get("zip", "")
                    results["lat"] = ip_data.get("lat", 0.0)
                    results["lon"] = ip_data.get("lon", 0.0)
                    results["timezone"] = ip_data.get("timezone", "")
                    results["offset"] = ip_data.get("offset", 0)
                    results["currency"] = ip_data.get("currency", "")
                    results["isp"] = ip_data.get("isp", "")
                    results["org"] = ip_data.get("org", "")
                    results["as"] = ip_data.get("as", "")
                    results["asname"] = ip_data.get("asname", "")
                    results["mobile"] = ip_data.get("mobile", False)
                    results["proxy"] = ip_data.get("proxy", False)
                    results["hosting"] = ip_data.get("hosting", False)
                else:
                    # Extract filtered information
                    results["IP"] = ip
                    results["ISP_found"] = ip_data.get("isp", "")
                    results["City_found"] = ip_data.get("city", "")
                    results["Country_found"] = ip_data.get("country", "")
                    asn = ip_data.get("as", "")
                    results["ASN_found"] = asn
                    
                    # Check for known issues (proxy, hosting, mobile)
                    known_issues = []
                    if ip_data.get("proxy", False):
                        known_issues.append("Proxy detected")
                    if ip_data.get("hosting", False):
                        known_issues.append("Hosting/VPS detected")
                    if ip_data.get("mobile", False):
                        known_issues.append("Mobile network")
                    
                    if known_issues:
                        results["Known_Issues_found"] = ", ".join(known_issues)
                    else:
                        results["Known_Issues_found"] = "None"
            else:
                error_msg = ip_data.get("message", "Unknown error from API")
                results["errors"].append(f"API error: {error_msg}")
        else:
            results["errors"].append(f"HTTP error: {response.status_code}")
            
    except requests.exceptions.RequestException as e:
        results["errors"].append(f"Network error: {str(e)}")
    except Exception as e:
        results["errors"].append(f"Unexpected error: {str(e)}")
    
    return results



def main():
    if len(sys.argv) < 2:
        error_result = {
            "error": "Usage: python ip_lookup.py <ip> [--all]"
        }
        print(json.dumps(error_result, indent=2))
        sys.exit(1)
    
    ip = sys.argv[1]
    show_all = "--all" in sys.argv

    results = lookup_ip(ip, show_all)
    print(json.dumps(results, indent=2))


if __name__ == "__main__":
    main()
