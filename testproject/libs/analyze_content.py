#!/usr/bin/env python3
"""
Analyze content structure and basic quality metrics.
Used as the entry point for the content-review-with-auto-revision pipeline.
"""

import json
import sys
from typing import Dict, Any

def count_words(text: str) -> int:
    """Count words in text."""
    return len(text.split())

def count_sentences(text: str) -> int:
    """Estimate sentence count."""
    return len([s for s in text.split('.') if s.strip()])

def analyze_content(content: str, guidelines: str, tone: str) -> Dict[str, Any]:
    """Analyze content structure and basic quality metrics."""
    
    words = count_words(content)
    sentences = count_sentences(content)
    paragraphs = len([p for p in content.split('\n\n') if p.strip()])
    
    avg_sentence_length = words / sentences if sentences > 0 else 0
    
    has_intro = len(content) > 0 and content[0].isupper()
    has_sections = '\n#' in content or '\n##' in content
    
    analysis = {
        "metrics": {
            "word_count": words,
            "sentence_count": sentences,
            "paragraph_count": paragraphs,
            "avg_sentence_length": round(avg_sentence_length, 1)
        },
        "structure": {
            "has_introduction": has_intro,
            "has_sections": has_sections,
            "is_well_organized": has_sections and paragraphs >= 2
        },
        "analysis": f"""Content Analysis Results:
- Word Count: {words} words
- Structure: {paragraphs} paragraphs, {sentences} sentences
- Average Sentence Length: {avg_sentence_length:.1f} words
- Tone Target: {tone}
- Has Sections: {has_sections}
- Well Organized: {has_sections and paragraphs >= 2}

Quality Considerations:
- Readability: {'Good' if avg_sentence_length < 20 else 'May be complex' if avg_sentence_length < 25 else 'Complex'} (avg {avg_sentence_length:.1f} words/sentence)
- Structure: {'Well-organized' if has_sections else 'Consider adding sections'}
- Length: {'Concise' if words < 500 else 'Moderate' if words < 1500 else 'Comprehensive'}

Guidelines to consider:
{guidelines}

Next step: Content will be reviewed against quality gates for clarity, 
completeness, tone consistency, and guideline compliance."""
    }
    
    return analysis

def main():
    """Main entry point for the pipeline."""
    try:
        # Read from stdin (provided by SignalBox pipeline)
        input_data = json.loads(sys.stdin.read())
        
        content = input_data.get('content', '')
        guidelines = input_data.get('guidelines', '')
        tone = input_data.get('tone', 'professional')
        
        if not content:
            print(json.dumps({
                "error": "No content provided",
                "analysis": "Content field is required"
            }))
            sys.exit(1)
        
        result = analyze_content(content, guidelines, tone)
        print(json.dumps(result, indent=2))
        
    except json.JSONDecodeError as e:
        print(json.dumps({
            "error": f"Invalid JSON input: {e}",
            "analysis": "Failed to parse input"
        }))
        sys.exit(1)
    except Exception as e:
        print(json.dumps({
            "error": str(e),
            "analysis": "Analysis failed"
        }))
        sys.exit(1)

if __name__ == '__main__':
    main()
