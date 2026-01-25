import datetime


def height_to_date_sup(
    block_height, known_block_height, known_block_date, block_time_data
):
    """
    Convert block height to datetime using variable block times from JSON data.
    """
    # Convert block_time_data keys to integers and sort
    sorted_keys = sorted(int(k) for k in block_time_data.keys())
    if not sorted_keys:
        raise ValueError("Block time data is empty")

    delta_blocks = block_height - known_block_height
    if delta_blocks == 0:
        return known_block_date

    total_seconds = 0.0
    current_block = known_block_height
    remaining = abs(delta_blocks)
    direction = 1 if delta_blocks > 0 else -1

    def find_range_start(block):
        # Binary search to find largest key <= block
        left, right = 0, len(sorted_keys) - 1
        best = sorted_keys[0]
        while left <= right:
            mid = (left + right) // 2
            if sorted_keys[mid] <= block:
                best = sorted_keys[mid]
                left = mid + 1
            else:
                right = mid - 1
        return best

    while remaining > 0:
        # Find current block time range
        range_start = find_range_start(current_block)
        block_time = block_time_data[str(range_start)]

        # Calculate range boundaries
        range_end = range_start + 500000 - 1

        if direction == 1:  # Moving forward
            blocks_in_range = (
                min(range_end, current_block + remaining - 1) - current_block + 1
            )
        else:  # Moving backward
            blocks_in_range = (
                current_block - max(range_start, current_block - remaining + 1) + 1
            )

        # Use minimum of blocks in range and remaining blocks needed
        process_blocks = min(blocks_in_range, remaining)
        total_seconds += process_blocks * block_time

        # Update counters
        current_block += direction * process_blocks
        remaining -= process_blocks

    # Calculate final datetime
    time_delta = datetime.timedelta(seconds=total_seconds)
    return (
        known_block_date + time_delta
        if delta_blocks > 0
        else known_block_date - time_delta
    )
