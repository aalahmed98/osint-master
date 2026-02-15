# Web Scraping Guide for Name Lookup

## Is Web Scraping Free?

**Yes, web scraping is completely FREE** - no API costs, no subscription fees. However, there are important legal and ethical considerations:

### ✅ What's Generally Legal:
- Scraping **publicly available** data (no login required)
- Respecting rate limits and server resources
- Following robots.txt guidelines
- Using data for personal/research purposes

### ⚠️ What to Avoid:
- Bypassing login/paywalls
- Violating Terms of Service
- Overloading servers with too many requests
- Scraping copyrighted content for commercial use
- Ignoring robots.txt disallow rules

## How to Use the Web Scraping Implementation

### Step 1: Install Dependencies

```bash
pip install -r requirements.txt
```

This installs:
- `requests` - for HTTP requests
- `beautifulsoup4` - for HTML parsing
- `lxml` - for faster HTML parsing

### Step 2: Find Target Websites

You need to find people search websites that:
1. Don't require login
2. Allow scraping (check robots.txt)
3. Have search functionality

**Example sites to research:**
- Public directory services
- Government public records (if available)
- Open data portals
- Social media public profiles (with caution)

### Step 3: Customize the Scraper

Edit `search_people_free_api()` function in `name_lookup.py`:

```python
search_urls = [
    "https://example-site.com/search?first={first_name}&last={last_name}",
    # Add more URLs here
]
```

### Step 4: Customize HTML Parsing

The `extract_person_data_from_html()` function needs to be customized for each site's HTML structure.

**How to find the right selectors:**
1. Open the website in your browser
2. Right-click → Inspect Element
3. Find the HTML structure for person results
4. Update the selectors in `extract_person_data_from_html()`

**Example:**
```python
# If the site uses <div class="person-result"> for each person:
person_containers = soup.find_all('div', class_='person-result')

# If names are in <h3 class="name">:
name_elem = container.find('h3', class_='name')
```

## Best Practices

### 1. Rate Limiting
The code includes automatic delays (2+ seconds between requests). Don't reduce this!

### 2. Check robots.txt
```python
if not check_robots_txt("https://example.com"):
    print("Scraping not allowed by robots.txt")
    return []
```

### 3. Error Handling
The code includes retry logic and error handling. Don't remove it!

### 4. Respect Server Resources
- Don't scrape too aggressively
- Use delays between requests
- Don't scrape during peak hours if possible

## Legal Considerations

### Terms of Service
- **Always read the ToS** before scraping
- Some sites explicitly prohibit scraping
- Violating ToS can lead to legal issues

### Privacy Laws
- **GDPR** (EU): Requires consent for personal data
- **CCPA** (California): Similar privacy protections
- Only collect data you need
- Consider anonymizing data

### Copyright
- Facts/data are usually not copyrighted
- But website design/layout may be
- Don't republish large amounts of content

## Example: Customizing for a Specific Site

Let's say you want to scrape "ExamplePeopleSearch.com":

1. **Check robots.txt:**
   ```
   https://examplepeoplesearch.com/robots.txt
   ```

2. **Find the search URL pattern:**
   - Search manually on the site
   - Look at the URL: `https://examplepeoplesearch.com/search?q=John+Doe`

3. **Inspect HTML structure:**
   - Right-click a result → Inspect
   - Find the container: `<div class="result-item">`
   - Find name: `<span class="person-name">John Doe</span>`
   - Find location: `<div class="location">New York, NY</div>`

4. **Update the code:**
   ```python
   def extract_person_data_from_html(soup: BeautifulSoup) -> List[Dict]:
       results = []
       # Custom selector for this site
       person_containers = soup.find_all('div', class_='result-item')
       
       for container in person_containers:
           person_data = {}
           
           # Extract name
           name_elem = container.find('span', class_='person-name')
           if name_elem:
               # Process name...
           
           # Extract location
           loc_elem = container.find('div', class_='location')
           if loc_elem:
               # Process location...
           
           results.append(person_data)
       
       return results
   ```

## Troubleshooting

### "Connection refused" or "Timeout"
- Site may be blocking you
- Try increasing delays
- Check if site is down

### "No data extracted"
- HTML structure may have changed
- Inspect the actual HTML
- Update selectors

### "Blocked by site"
- Site may have anti-scraping measures
- Try different User-Agent
- Increase delays
- Consider using a different site

## Alternative: Use Free APIs Instead

If scraping is too complex or legally risky, consider:
- **Hunter.io** - 25 free searches/month
- **Reverse WHOIS API** - 500 free credits
- **Public record APIs** - Various free tiers

See the code comments for more API options.

## Need Help?

1. Check the HTML structure of your target site
2. Test selectors in Python console
3. Start with one site, get it working, then add more
4. Always test with rate limiting enabled
