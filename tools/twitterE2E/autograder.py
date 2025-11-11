import requests
import sys
import argparse


def fetch_content(url):
    try:
        response = requests.get(url, timeout=30)
        response.raise_for_status()
        return response.text
    except Exception:
        return None


def compare_urls(params, reference_url, test_url):
    url_a = f"{reference_url}?{params}"
    url_b = f"{test_url}?{params}"

    content_a = fetch_content(url_a)
    content_b = fetch_content(url_b)

    if not content_a or not content_b:
        return False

    lines_a = content_a.strip().split("\n")
    lines_b = content_b.strip().split("\n")

    # Skip first line (team info), compare data records only
    records_a = set(line.strip() for line in lines_a[1:] if line.strip())
    records_b = set(line.strip() for line in lines_b[1:] if line.strip())

    return records_a == records_b and len(lines_a) == len(lines_b)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="CICD Autograder")
    parser.add_argument(
        "-v", "--verbose", action="store_true", help="Show all test results"
    )
    parser.add_argument("--reference", required=True, help="Reference URL")
    parser.add_argument("--test", required=True, help="Test URL")
    parser.add_argument("--cases", default="cases.txt", help="Test cases file")

    args = parser.parse_args()

    with open(args.cases, "r", encoding="utf-8") as f:
        cases = [line.strip() for line in f if line.strip()]

    passed = 0
    failed_cases = []

    for i, params in enumerate(cases, 1):
        result = compare_urls(params, args.reference, args.test)

        if result:
            passed += 1
            if args.verbose:
                print(f"CASE#{i}, right")
        else:
            failed_cases.append((i, params))
            print(f"CASE#{i}, wrong: {params}")

    # Summary
    total = len(cases)
    all_passed = passed == total

    print(f"\nResult: {'ALL PASS' if all_passed else 'FAILED'}")
    print(f"Passed: {passed}/{total}")

    sys.exit(0 if all_passed else 1)
