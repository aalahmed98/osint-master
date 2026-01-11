"""
Subdomain Takeover Detection using crt.sh
Checks for subdomains of a domain and identifies potential takeover risks
Outputs JSON only for Go integration.
"""

import json
import sys
import requests
import socket
from datetime import datetime
from typing import Dict, List, Optional
from urllib.parse import urlparse

def get_subdomains_from_crtsh(domain: str) -> List[Dict]:
    """Get subdomains from crt.sh API"""
    subdomains = []
    seen = set()
    
    try:
        url = f"https://crt.sh/?q=%25.{domain}&output=json"
        response = requests.get(url, timeout=30)
        
        if response.status_code == 200:
            data = response.json()
            for entry in data:
                name_value = entry.get('name_value', '')
                not_after = entry.get('not_after', '')
                
                for name in name_value.split('\n'):
                    name = name.strip()
                    if name.startswith('*.'):
                        name = name[2:]
                    
                    if name and name != domain and name.endswith('.' + domain):
                        if name not in seen:
                            seen.add(name)
                            subdomains.append({
                                'subdomain': name,
                                'not_after': not_after
                            })
        else:
            return []
    except Exception as e:
        return []
    
    return subdomains

def get_ip_address(hostname: str) -> Optional[str]:
    """Get IP address for a hostname"""
    try:
        if '://' in hostname:
            hostname = urlparse(hostname).netloc
        if ':' in hostname:
            hostname = hostname.split(':')[0]
        
        ip = socket.gethostbyname(hostname)
        return ip
    except (socket.gaierror, socket.herror, OSError):
        return None

def check_cname_takeover(hostname: str) -> Optional[Dict]:
    """Check if a subdomain has a CNAME pointing to a potentially vulnerable service"""
    try:
        if '://' in hostname:
            hostname = urlparse(hostname).netloc
        if ':' in hostname:
            hostname = hostname.split(':')[0]
        
        try:
            import dns.resolver
            answers = dns.resolver.resolve(hostname, 'CNAME')
            for rdata in answers:
                target = str(rdata.target).rstrip('.')
                
                vulnerable_patterns = [
                    ('s3.amazonaws.com', 'AWS S3 bucket'),
                    ('cloudfront.net', 'AWS CloudFront distribution'),
                    ('azurewebsites.net', 'Azure App Service'),
                    ('herokuapp.com', 'Heroku app'),
                    ('github.io', 'GitHub Pages'),
                    ('readthedocs.io', 'Read the Docs'),
                    ('bitbucket.io', 'Bitbucket Pages'),
                    ('fastly.com', 'Fastly service'),
                    ('shopify.com', 'Shopify store'),
                ]
                
                for pattern, service_name in vulnerable_patterns:
                    if pattern in target.lower():
                        try:
                            socket.gethostbyname(target)
                            return None
                        except (socket.gaierror, socket.herror, OSError):
                            return {
                                'subdomain': hostname,
                                'cname_target': target,
                                'service': service_name,
                                'risk': f'CNAME record points to a non-existent {service_name}'
                            }
        except ImportError:
            pass
        except (dns.resolver.NXDOMAIN, dns.resolver.NoAnswer, dns.resolver.NoNameservers):
            pass
        except Exception:
            pass
    except Exception:
        pass
    
    return None

def format_cert_date(date_str: str) -> str:
    """Format certificate date"""
    if not date_str:
        return "Not found"
    try:
        dt = datetime.fromisoformat(date_str.replace('Z', '+00:00'))
        return dt.strftime('%Y-%m-%d')
    except:
        return date_str

def lookup_domain(domain: str) -> Dict:
    """Main lookup function"""
    result = {
        "main_domain": domain,
        "subdomains": [],
        "takeover_risks": [],
        "errors": []
    }
    
    try:
        subdomain_data = get_subdomains_from_crtsh(domain)
        
        for sub_info in subdomain_data:
            subdomain = sub_info['subdomain']
            cert_expiry = sub_info.get('not_after', '')
            
            ip = get_ip_address(subdomain)
            cert_date = format_cert_date(cert_expiry)
            
            subdomain_entry = {
                "subdomain": subdomain,
                "ip": ip if ip else "Not found",
                "cert_expiry": cert_date
            }
            result["subdomains"].append(subdomain_entry)
            
            takeover_risk = check_cname_takeover(subdomain)
            if takeover_risk:
                result["takeover_risks"].append(takeover_risk)
    
    except Exception as e:
        result["errors"].append(f"Error during lookup: {str(e)}")
    
    return result

def main():
    if len(sys.argv) < 2:
        error_result = {
            "error": "Usage: python takeover.py <domain>"
        }
        print(json.dumps(error_result, indent=2))
        sys.exit(1)
    
    domain = sys.argv[1]
    if '://' in domain:
        domain = urlparse(domain).netloc
    if domain.startswith('www.'):
        domain = domain[4:]
    
    results = lookup_domain(domain)
    print(json.dumps(results, indent=2))

if __name__ == "__main__":
    main()
