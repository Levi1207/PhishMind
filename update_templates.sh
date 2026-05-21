#!/bin/bash

cd /home/levi/Developer/PhishMind

# Update GitHub template
sqlite3 phishmind.db <<EOF
UPDATE templates SET page_html = '$(cat templates/github_page.html | sed "s/'/''/g")' WHERE id = 3;
EOF

# Update Facebook template
sqlite3 phishmind.db <<EOF
UPDATE templates SET page_html = '$(cat templates/facebook_page.html | sed "s/'/''/g")' WHERE id = 2;
EOF

# Update Microsoft template
sqlite3 phishmind.db <<EOF
UPDATE templates SET page_html = '$(cat templates/microsoft_page.html | sed "s/'/''/g")' WHERE id = 1;
EOF

echo "Templates updated successfully!"
