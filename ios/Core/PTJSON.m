#import "PTJSON.h"

NSString *PTStr(id v) { return [v isKindOfClass:[NSString class]] && [v length] ? v : nil; }

NSDictionary *PTDict(id v) { return [v isKindOfClass:[NSDictionary class]] ? v : nil; }

NSArray *PTArray(id v) { return [v isKindOfClass:[NSArray class]] ? v : @[]; }

NSURL *PTURL(id v, NSString *scheme) {
    NSString *s = PTStr(v);
    NSURL *u = s ? [NSURL URLWithString:s] : nil;
    if (!u || ![u.scheme isEqualToString:scheme ?: @"https"]) return nil;
    if (!scheme && !u.host.length) return nil;
    return u;
}

NSDate *PTDate(id v) {
    NSString *s = PTStr(v);
    // date and time, an optional fraction, then Z or ±hh:mm
    if (s.length < 20 || [s characterAtIndex:10] != 'T') return nil;
    NSString *head = [s substringToIndex:19], *rest = [s substringFromIndex:19];
    double fraction = 0;
    if ([rest hasPrefix:@"."]) {
        NSUInteger i = 1;
        while (i < rest.length && [rest characterAtIndex:i] >= '0' && [rest characterAtIndex:i] <= '9') i++;
        if (i == 1) return nil;
        fraction = [[@"0" stringByAppendingString:[rest substringToIndex:i]] doubleValue];
        rest = [rest substringFromIndex:i];
    }
    static NSDateFormatter *f;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        f = [NSDateFormatter new];
        f.locale = [NSLocale localeWithLocaleIdentifier:@"en_US_POSIX"];
        f.calendar = [[NSCalendar alloc] initWithCalendarIdentifier:@"gregorian"]; // NSCalendarIdentifierGregorian: not in the 10.9 SDK
        f.dateFormat = @"yyyy-MM-dd'T'HH:mm:ssZZZZZ";
    });
    if (!([rest isEqualToString:@"Z"] || (rest.length == 6 && ([rest hasPrefix:@"+"] || [rest hasPrefix:@"-"])))) return nil;
    NSDate *d;
    @synchronized (f) { d = [f dateFromString:[head stringByAppendingString:rest]]; }
    if (!d || [head hasPrefix:@"0001-"]) return nil;
    return [d dateByAddingTimeInterval:fraction];
}
