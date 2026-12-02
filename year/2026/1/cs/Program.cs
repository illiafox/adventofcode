var input = new Dictionary<int, int>();
while (Console.ReadLine() is string line && line.Length > 0)
{
    var num = int.Parse(line);

    if (input.ContainsKey(num)) input[num] += 1;
    else input.Add(num, 1);
}

long Solution(Dictionary<int, int> counters, Comparer<int> comparer)
{

    var maxQueue = new PriorityQueue<int, int>(comparer);

    foreach( KeyValuePair<int, int> kvp in counters )
    {
        maxQueue.Enqueue(kvp.Key, kvp.Value);
    }

    long result = 1;

    for (int i = 0; i < 3; i++)
    {
        var res = maxQueue.Dequeue();
        result *= res;
    }

    return result;
}


var inverseComparer = Comparer<int>.Create((a, b) => 0 - a.CompareTo(b));
Console.WriteLine($"Part 1: {Solution(input,inverseComparer)}"); // 392977760

var comparer = Comparer<int>.Default;
Console.WriteLine($"Part 2: {Solution(input,comparer)}"); // 93999312
