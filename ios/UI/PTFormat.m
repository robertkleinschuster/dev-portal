#import "PTFormat.h"
#import "DPProvision.h"

static NSLocale *German(void) { return [NSLocale localeWithLocaleIdentifier:@"de_DE"]; }

NSString *PTDateText(NSDate *date) {
    if (!date) return @"–";
    static NSDateFormatter *f;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        f = [NSDateFormatter new];
        f.locale = German();
        [f setLocalizedDateFormatFromTemplate:@"dMMMy"];   // "5. Dez. 2026" (the medium style writes 05.12.2026)
    });
    return [[f stringFromDate:date] stringByReplacingOccurrencesOfString:@" " withString:@"\u00a0"];   // a date never breaks inside
}

NSString *PTAgoText(NSDate *date) {
    if (!date) return @"–";
    NSTimeInterval ago = -date.timeIntervalSinceNow;
    if (ago < 60) return @"gerade eben";
    static NSRelativeDateTimeFormatter *f;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        f = [NSRelativeDateTimeFormatter new];
        f.locale = German();
        f.unitsStyle = NSRelativeDateTimeFormatterUnitsStyleShort;
    });
    return [f localizedStringForDate:date relativeToDate:[NSDate date]];
}

NSString *PTSizeText(long long bytes) {
    if (bytes <= 0) return @"–";
    NSByteCountFormatter *f = [NSByteCountFormatter new];
    f.countStyle = NSByteCountFormatterCountStyleFile;
    NSString *s = [f stringFromByteCount:bytes];
    return [s stringByReplacingOccurrencesOfString:@"." withString:@","];   // the formatter follows the device's region
}

NSString *PTVersionText(NSString *version, NSString *build) {
    return [NSString stringWithFormat:@"%@ (%@)", version, build];
}

NSInteger PTDaysLeft(NSDate *date) { return [DPProvision daysFrom:[NSDate date] until:date]; }

NSString *PTDaysLeftText(NSDate *date) {
    NSInteger days = PTDaysLeft(date);
    if (date.timeIntervalSinceNow < 0) return @"abgelaufen";
    if (days == 0) return @"läuft heute ab";
    if (days == 1) return @"noch 1 Tag";
    return [NSString stringWithFormat:@"noch %ld Tage", (long)days];
}

NSString *PTFamiliesText(PTApp *app) {
    if (app.forPhone && app.forPad) return @"iPhone und iPad";
    if (app.forPad) return @"iPad";
    if (app.forPhone) return @"iPhone";
    return @"";
}

NSString *PTDeviceSymbol(PTDeviceKind kind) {
    switch (kind) {
        case PTDevicePhone: return @"iphone";
        case PTDevicePad: return @"ipad";
        case PTDeviceIOS: return @"ipad.and.iphone";
        case PTDeviceOther: return @"desktopcomputer";
    }
    return @"desktopcomputer";
}
