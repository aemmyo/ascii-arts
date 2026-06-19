# ascii-art

## Description
    This project is a simple ASII Art Generator written in G0.
    It takes a string input and converts it into a stylized ASCII representation using predefined banner fonts

##  Feature
    Converts text into ASCII Art
    Supports different banner styles (e.g. standard, shadow, thinkertoy)
    Handles multi-line input
    Clean and readable CLI output

## How It Works
    Read the banner file.
    Store each printable ASCII character in a map.
    Split the input text into lines.
    For each character:
        Find its ASCII-art representation.
        Print the corresponding row.
    Display the final ASCII-art text.

## How to run
1. Clone the repository
    git clone https://github.com/yourusername/ascii-art.git
2. Navigate into the project
    cd ascii-art
3. Run the program
    go run . "Hello"

## With Banner style
    go run . "Hello" standard.txt   
    go run . "Hello" shadow.txt 
    go run . "Hello" thinkertoy.txt 

## Example Output
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                              